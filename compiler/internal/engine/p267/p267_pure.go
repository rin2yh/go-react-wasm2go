package p267

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p266"
	"math"
	"unsafe"
)

func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, e, i, I, J, q, K, L, N, O, j, P int32
	var r, Q, R, S, g, k, T, d, s, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, t, ag, ah, ai, l, u, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, v, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var y, z, A, aQ, p, B, C, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(G-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = f + base.I32_trunc_sat_f64_u(a2)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694476426500374528
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	if q != 0 {
		goto h
	}
	K = Fn10115(m, 725192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2481432, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	if r != 0 {
		goto j
	}
	Q = Fn10115(m, 725216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2481504, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5493264)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	p = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, h)
	a = m.M
	p = aQ
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, g, e, j, J, K, r, L, N, O, P, p, f int32
	var s, Q, R, S, h, k, T, d, t, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, u, ag, ah, ai, l, v, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, w, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var z, A, B, aQ, q, C, D, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, i, a6, E, F float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	j = g + base.I32_trunc_sat_f64_u(a2)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694472578209677312
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if r != 0 {
		goto h
	}
	L = Fn10115(m, 724800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(L)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2480712, b+376)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 2
	Fn9120(m, b+576, p)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = g + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if s != 0 {
		goto j
	}
	Q = Fn10115(m, 724824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2480784, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5492760)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	A = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(A) {
		goto p
	}
	B = A
q:
	q = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if y == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	q = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
o:
	if base.F64_ge(i, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, i)
	a = m.M
	q = aQ
	goto g
p:
	B = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, D, E, F, f, G, H, I, k, J, l, c, K int32
	var n, L, N, O, P, o, Q, p, d, R, q, S, T, U, h, i int32
	var r, s, V, W, X, j, t, Y, u, e, Z, v, aa, ab, ac int32
	var g, ad, ae, af, ag, ah, ai, aj, ak, w, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, x, ax, ay, az, aA, aB, y, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, z, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(B-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	Fn10157(m, b+496, b+320, 710344, 5587728)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if E != 72 {
		goto d
	}
	F = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+496))
	G = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aW))+12))
	if G == F {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	Fn10157(m, b+400, b+192, 111680, 5587800)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aX
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn10157(m, b+400, b+176, 3152, 5587872)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	k = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(k)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = 4
	Fn9120(m, b+432, l)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	c = f + base.I32_trunc_sat_f64_u(a0)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ak)
	K = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4689017694865850368
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aY
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	if n != 0 {
		goto f
	}
	L = Fn10115(m, 753384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(L)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn9394(m, b+400, b+160, 2498496, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn9870(m, b+400, b+128, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	m.G0 = b + 2560
	return
a:
	return
d:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	Fn10157(m, b+400, b+304, 111680, 6303912)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a4
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	Fn10157(m, b+432, b+288, 3152, 6303984)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	t = j + l1
	a5 = *(*float64)(unsafe.Add(a, uint32(t)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	u = 4
	Fn9120(m, b+416, u)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	e = j + base.I32_trunc_sat_f64_u(a7)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aK)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4689017694865850368
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = a6
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = a5
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if v != 0 {
		goto h
	}
	aa = Fn10115(m, 908176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(aa)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	Fn9394(m, b+400, b+272, 5588016, b+256)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	Fn9870(m, b+400, b+240, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
e:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn10157(m, b+480, b+80, 3152, 5587944)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = f + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	p = 4
	Fn9120(m, b+448, p)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = f + base.I32_trunc_sat_f64_u(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aw)
	R = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(R)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4689017694865850368
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a2
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = a1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	if q != 0 {
		goto j
	}
	S = Fn10115(m, 753432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(S)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn9394(m, b+464, b+64, 2498568, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
k:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	h = Fn10049(m, U, 72)
	a = m.M
	i = f + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	r = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + r
	s = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn10109(m, h, s, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(h)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	Fn9301(m, b+464, b+r, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto g
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	goto i
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, g, e, j, J, K, r, L, N, O, P, p, f int32
	var s, Q, R, S, h, k, T, d, t, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, u, ag, ah, ai, l, v, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, w, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var z, A, B, aQ, q, C, D, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, i, a6, E, F float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	j = g + base.I32_trunc_sat_f64_u(a2)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694472578209677312
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if r != 0 {
		goto h
	}
	L = Fn10115(m, 724744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(L)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2480568, b+376)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 2
	Fn9120(m, b+576, p)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = g + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if s != 0 {
		goto j
	}
	Q = Fn10115(m, 724768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2480640, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5492688)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	A = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(A) {
		goto p
	}
	B = A
q:
	q = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if y == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	q = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
o:
	if base.F64_ge(i, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, i)
	a = m.M
	q = aQ
	goto g
p:
	B = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, f, e, q, g, J, r, K, L, N, O, j, P int32
	var s, Q, R, S, h, k, T, d, t, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, u, ag, ah, ai, l, v, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, w, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var z, A, B, aQ, p, C, D, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, i, a6, E, F float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	q = 2
	Fn9120(m, b+640, q)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = f + base.I32_trunc_sat_f64_u(a2)
	J = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694454230109388800
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694445983772180480
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if r != 0 {
		goto h
	}
	K = Fn10115(m, 722608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2477400, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if s != 0 {
		goto j
	}
	Q = Fn10115(m, 722656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2477472, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5486928)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	A = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(A) {
		goto p
	}
	B = A
q:
	p = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if y == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
o:
	if base.F64_ge(i, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, i)
	a = m.M
	p = aQ
	goto g
p:
	B = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, b, aj, ak, al, i, c, y, d, am, j, r, an, z, A, B int32
	var ao, ap, C, e, aq, k, s, ar, D, E, F, as, at, au, l, t int32
	var av, G, H, I, aw, ax, J, f, ay, n, u, az, K, L, N, O int32
	var aA, P, g, aB, o, v, aC, Q, R, S, T, aD, U, h, aE, p int32
	var w, aF, V, W, X, Y, aG, aH, aI int32
	var Z, aJ, aK, q, aL, aM, aN, aO, aa, aP, aQ, aR, aS, aT, ab, aU int64
	var aV, aW, aX, aY, ac, aZ, a0, a1, a2, a3, ad, a4, a5, a6, a7, a8 int64
	var ae, a9, ba, bb, bc, bd, be int64
	var af, ag, x, ah, bf, bg, bh, bi, bj, bk, bl float64
	ai = m.G0
	b = ai - 2304
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aj-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Z+-1) {
		goto n
	}
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 470024)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn10106(m, i, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+y))) = i
	if base.I32_wrap_i64(q) == i {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 72
	ah = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = x
	if q == 7 {
		goto p
	}
	d = 0
q:
	if d == 0 {
		j = i
		goto r
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = am
r:
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[23])))
	if int32(uint32(r)>>16) != j {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	z = c + an
	A = r & 65535
	B = A << 3
	*(*float64)(unsafe.Add(a, uint32(z+B+r&65528)+8)) = ah
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))) = uint8(ao)
	Fn10056(m, d)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aa
	C = 0
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == aa {
		goto t
	}
	e = C
u:
	if e == 0 {
		k = C
		goto v
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	k = aq
v:
	if k == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[24])))
	if int32(uint32(s)>>16) != k {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	D = c + ar
	E = s & 65535
	F = E << 3
	*(*int64)(unsafe.Add(a, uint32(D+F+s&65528)+8)) = 0
	as = 7
	*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))) = uint8(as)
	Fn10056(m, e)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = x
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ab
	if d != 0 {
		goto x
	}
	l = 0
y:
	if l == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[25])))
	if int32(uint32(t)>>16) != l {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	G = c + av
	H = t & 65535
	I = H << 3
	*(*int64)(unsafe.Add(a, uint32(G+I+t&65528)+8)) = 0
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))) = uint8(aw)
z:
	J = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto A
	}
	f = J
B:
	if f == 0 {
		n = J
		goto C
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	n = ay
C:
	if n == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[26])))
	if int32(uint32(u)>>16) != n {
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + az
	L = u & 65535
	N = 3
	O = L << (uint(N) % 32)
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(K+O+u&65528)+8)) = bh
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < uint32(N) {
		goto j
	}
	Fn10056(m, f)
	a = m.M
j:
	P = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto D
	}
	g = P
E:
	if g == 0 {
		o = P
		goto F
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	o = aB
F:
	if o == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[27])))
	if int32(uint32(v)>>16) != o {
		goto k
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Q = c + aC
	R = v & 65535
	S = 3
	T = R << (uint(S) % 32)
	bj = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(Q+T+v&65528)+8)) = bj
	*(*uint8)(unsafe.Add(a, uint32(Q+R+T&524224))) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < uint32(S) {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	U = 0
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto G
	}
	h = U
H:
	if h == 0 {
		p = U
		goto I
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	p = aE
I:
	if p == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[28])))
	if int32(uint32(w)>>16) != p {
		goto m
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	V = c + aF
	W = w & 65535
	X = 3
	Y = W << (uint(X) % 32)
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(V+Y+w&65528)+8)) = bl
	*(*uint8)(unsafe.Add(a, uint32(V+W+Y&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(X) {
		goto b
	}
	Fn10056(m, h)
	a = m.M
b:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	m.G0 = b + 2304
	return
n:
	if Z == 0 {
		goto e
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	al = Fn10003(m, b+192)
	a = m.M
	if al == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = base.I32_trunc_sat_f64_u(x)
	goto q
f:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	Fn9166(m, b+2288, b+176, 469752, b+160, 4241616, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
t:
	e = base.I32_trunc_sat_f64_u(bf)
	goto u
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	Fn9166(m, b+2288, b+144, 469768, b+128, 4241688, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
x:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = au
	goto y
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn9166(m, b+2288, b+112, 469784, b+96, 4241760, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto z
A:
	f = base.I32_trunc_sat_f64_u(bg)
	goto B
i:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn9166(m, b+2288, b+80, 469808, b+64, 4241832, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto j
D:
	g = base.I32_trunc_sat_f64_u(bi)
	goto E
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn9166(m, b+2288, b+48, 469824, b+32, 4241904, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto l
G:
	h = base.I32_trunc_sat_f64_u(bk)
	goto H
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9166(m, b+2288, b+16, 469784, b, 4241976, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, S, i, d, T, c, f, U, o, j, V, p, W int32
	var X, Y, Z, aa, ab, q, r, ac, ad, k, ae, af, s, ag, ah, ai int32
	var l, aj, ak, t, al, am, u, g, v, an, ao, w, h, ap, x, aq int32
	var ar, as int32
	var e, at, au, y, av, aw, ax, z, A, ay, az, aA, aB, aC, aD, aE int64
	var aF, B, n, aG, C, aH, aI, D, aJ, aK, aL, aM, E, aN, aO, aP int64
	var aQ, F, aR, aS, aT, aU, G, aV, aW, aX, H, I int64
	var aY, aZ, a0, J, K, L, N, O float64
	_ = S
	P = m.G0
	b = P - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(Q-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	S = 0
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	d = Fn10114(m, l1, 4)
	a = m.M
	T = Fn10113(m, i+4632, d)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + c
	U = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i32_u(T)
	Fn10056(m, d)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	o = 2
	Fn9120(m, b+464, o)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(b)+464))
	j = c + base.I32_trunc_sat_f64_u(aY)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(V)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if p != 0 {
		goto c
	}
	W = Fn10115(m, 520416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(W)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	Fn9394(m, b+368, b+256, 2316408, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	A = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	Fn9304(m, b+368, b+224, b+208, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn10113(m, i+4637, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn9166(m, b+480, b+176, 6328, b+160, 4445016, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(q)
	r = c + q
	B = int64(*(*uint8)(unsafe.Add(a, uint32(r)+3520)))
	aZ = *(*float64)(unsafe.Add(a, uint32(r)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	Fn9881(m, b+368, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	C = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = a0
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	ad = Fn10113(m, i+4634, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 6
	J = base.F64_convert_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = J
	Fn9120(m, b+368, 2)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	K = *(*float64)(unsafe.Add(a, uint32(b)+464))
	k = c + base.I32_trunc_sat_f64_u(K)
	ae = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = J
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(af)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if s != 0 {
		goto g
	}
	ag = Fn10115(m, 520488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ag)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	Fn9394(m, b+368, b+112, 2316552, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ai = Fn10113(m, i+4635, d)
	a = m.M
	Fn9120(m, b+432, 2)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = c + base.I32_trunc_sat_f64_u(L)
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(ai)
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ak)
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if t != 0 {
		goto i
	}
	al = Fn10115(m, 520512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(al)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	Fn9394(m, b+368, b+80, 2316624, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	u = 2
	Fn9120(m, b+416, u)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+416))
	g = c + base.I32_trunc_sat_f64_u(N)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = K
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if v != 0 {
		goto k
	}
	an = Fn10115(m, 520536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(an)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn9394(m, b+368, b+48, 2316696, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
l:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	w = 2
	Fn9120(m, b+400, w)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = c + base.I32_trunc_sat_f64_u(O)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aU)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4692685115900297216
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if x != 0 {
		goto m
	}
	aq = Fn10115(m, 520568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(aq)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn9394(m, b+368, b+16, 2316768, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
n:
	H = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = O
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2544
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(p)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(t)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(x)
	goto n
}
func Fn1421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, f, j, K int32
	var L, N, g, O, P, k, d, Q, R, l, S, T, n, e, U, V int32
	var o, W, X, Y int32
	var c, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, h, i int64
	var q, r, al, am, s, t, u, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, v, az, aA, aB, aC, aD, w, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, x int64
	var aP, aQ, aR, aS, aT float64
	y = m.G0
	b = y - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(z-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	Fn10157(m, b+592, b+384, 132312, 5940528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if p == 0 {
		goto c
	}
	if p != 7 {
		goto d
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto c
	}
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	Fn10157(m, b+576, b+368, 132312, 5940600)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	Fn10157(m, b+560, b+352, 111736, 5940672)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn9887(m, b+432, b+336, b+320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	Fn10157(m, b+432, b+304, 622144, 5940744)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	Fn10157(m, b+432, b+288, 139696, 5940816)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	H = Fn10129(m, b+272, 123616, 5)
	a = m.M
	if H != 0 {
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn10157(m, b+432, b+256, 139696, 5940888)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	J = Fn10129(m, b+240, 123656, 8)
	a = m.M
	if J == 0 {
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	Fn10157(m, b+528, b+224, 487464, 5940960)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	Fn10157(m, b+512, b+208, 149488, 5941032)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	Fn9886(m, b+496, b+192, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = Fn10106(m, 0, 2)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn10157(m, b+480, b+160, 622144, 5941104)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	Fn10157(m, b+432, b+144, 128032, 5941176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	k = 3
	Fn9120(m, b+464, k)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	d = f + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ay)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Q)
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if l != 0 {
		goto g
	}
	S = Fn10115(m, 873200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(S)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	Fn9394(m, b+432, b+128, 2585112, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+g))) = 1
	n = 3
	Fn9120(m, b+448, n)
	a = m.M
	aT = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = f + base.I32_trunc_sat_f64_u(aT)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(U)
	V = 18439
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695747599381037056
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(g)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	if o != 0 {
		goto i
	}
	W = Fn10115(m, 873240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(W)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn9394(m, b+432, b+80, 2585184, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9876(m, b+432, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2656
	return
a:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto j
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, b, r, s, Y, Z, aa, t, u, ab, ac, v, j, k, e, w int32
	var ad, ae, x, af, y, ag, z, A, B, f, d, l, ah, ai, C, aj int32
	var ak, al, D, g, am, E, an, ao, ap, aq, ar, as, at, au, av, F int32
	var aw, ax, ay, G, H, n, I, J, az, o, aA, aB, aC int32
	var c, aD, aE, p, h, K, aF, aG, L, N, aH, aI, aJ, aK, aL, aM int64
	var aN, O, aO, aP, aQ, P, aR, aS, Q, i, aT, aU, aV, aW, aX, R int64
	var aY, aZ, a0, a1, a2, S, T, a3, a4, a5 int64
	var q, U, V, a6, a7, W, a8, a9 float64
	_, _, _, _, _ = aa, ac, ad, at, aB
	X = m.G0
	b = X - 2672
	m.G0 = b
	r = -1
	s = 0
i:
	if r == 1 {
		B = s
		goto c
	}
	if 33030144 <= uint32(b+608) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(Y-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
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
	aa = 0
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = u
	ab = *(*int32)(unsafe.Add(a, _consts[38]))
	if t < ab {
		y = u
		goto e
	}
	ac = 0
	v = *(*int32)(unsafe.Add(a, _consts[37]))
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	if v <= j {
		w = j
		goto j
	}
	k = j
k:
	if k != 0 {
		goto l
	}
	e = 8
m:
	if e < v {
		k = e
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = e
	w = e
j:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[39]))
	x = Fn8674(m, ae, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[39])) = x
	if x != 0 {
		goto n
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = aC + -1
	m.G0 = b + 2672
	return
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto f
a:
	ay = int32(m.ExcTag)
	a3 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ay == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if B != 0 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto t
	}
	U = float64(0)
	if base.F64_gt(q, U)|base.F64_lt(q, U) != 1 {
		goto b
	}
g:
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	a9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn10157(m, b+576, b+40, 96504, 2621976)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto p
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto f
e:
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	z = ag + y*164 + -164
	A = b + 316
	if A == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	B = 0
	goto c
n:
	af = *(*int32)(unsafe.Add(a, _consts[37]))
	y = af
	goto e
l:
	e = k << 1
	goto m
u:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = au + -1
	S = *(*int64)(unsafe.Add(a, _consts[40]))
	T = *(*int64)(unsafe.Add(a, _consts[41]))
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	F = av + l1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	Fn10015(m, b+296)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto o
b:
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	V = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = V
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	C = f + ai
	K = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	a6 = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	Fn9870(m, b+528, b+264, b+248, b+232)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	Fn9878(m, b+512, b+216, b+200)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn9878(m, b+496, b+184, b+168)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 2
	Fn9120(m, b+384, D)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Fn9120(m, b+480, D)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(b)+480))
	g = f + base.I32_trunc_sat_f64_u(W)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a7
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(am)
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	if E != 0 {
		goto v
	}
	an = Fn10115(m, 96760)
	a = m.M
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(an)
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9394(m, b+352, b+152, 2099256, b+136)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
w:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = W
	P = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto x
	}
	Fn10056(m, l1)
	a = m.M
x:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn10157(m, b+464, b+120, 96504, 2099328)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	a8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a8
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn9876(m, b+336, b+104, b+88, b+72, b+56)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
t:
	if l&255 == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	ah = Fn10003(m, b+280)
	a = m.M
	if ah != 0 {
		goto g
	}
	goto b
v:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(E)
	goto w
q:
	G = int32(a3)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 316
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if J == 0 {
		goto h
	}
	if I == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if az == I {
		goto y
	}
	o = 0
z:
	if o != 0 {
		goto A
	}
	Fn66(m, n, H)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	r = o
	s = H
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	o = J
	goto z
}
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, ac, ad, ae, af, ag, v, ah, ai, aj, w, x, ak, al int32
	var f, d, am, y, an, ao, ap, z, A, q, g, aq, ar, as, at, c int32
	var B, au, h, C, av int32
	var i, D, aw, ax, E, F, ay, az, G, H, aA, aB, I, aC, aD, J int64
	var K, aE, aF, r, aG, L, N, aH, aI, aJ, aK, aL, aM, aN, aO, O int64
	var aP, aQ, j, P, aR, aS, aT, aU, aV, aW, aX, Q, aY, aZ, k, a0 int64
	var a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, R, l, ba, bb, S, n, e, T, o, p, s, bc, U, V float64
	var t, W, X, u, Y, Z float64
	aa = m.G0
	b = aa - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ab-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	Fn9878(m, b+528, b+336, b+320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = F
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	Fn9878(m, b+512, b+304, b+288)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(G) != 4 {
		goto c
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	I = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	Fn9070(m, b+496, 3, b+256, b+240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	l = a8
d:
	J = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn9878(m, b+432, b+224, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	if base.I32_wrap_i64(r) != 4 {
		goto e
	}
	L = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn9070(m, b+432, 3, b+176, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	ba = *(*float64)(unsafe.Add(a, uint32(b)+496))
	n = ba
f:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = n
	x = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	f = Fn10049(m, al, 72)
	a = m.M
	d = ak + f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	Fn10109(m, f, x, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4576918229304087675
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(f)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	Fn8761(m, b+432, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	e = base.F64_add(n, n)
	if base.F64_le(e, float64(1)) != 0 {
		goto g
	}
	T = base.F64_sub(float64(2), e)
h:
	o = base.F64_mul(l, T)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = o
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	p = *(*float64)(unsafe.Add(a, uint32(b)+432))
	y = base.F64_le(p, float64(1))
	if y != 0 {
		goto i
	}
	j = 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	if y != 0 {
		goto k
	}
	s = base.F64_sub(float64(2), p)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = s
	if base.I32_wrap_i64(j) != 4 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = l
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn9070(m, b+432, 2, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
n:
	V = base.F64_add(e, o)
	if base.F64_ne(e, float64(0)) != 0 {
		goto o
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+496))
	W = base.F64_add(t, t)
	u = base.F64_div(W, base.F64_add(p, t))
	Y = W
p:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = u
	ap = 3
	z = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[44]))))
	q = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	if uint32(aq) <= uint32(g) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45]))) = g + A
	ar = *(*int32)(unsafe.Add(a, _consts[47]))
	as = 72
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(g)>>4)))) = uint8(as)
	c = g
r:
	B = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	h = au + c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	C = 0
	Fn10109(m, c, C, b+64)
	a = m.M
	Z = float64(100)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_mul(u, Z)
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_mul(base.F64_mul(V, float64(0.5)), Z)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(c)
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av == C {
		goto s
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn10004(m, l0, b+16, b)
	a = m.M
t:
	m.G0 = b + 2592
	return
a:
	return
c:
	if G == 1 {
		v = b + 512
		goto u
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn9067(m, b+432, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = b + 432
u:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	a9 = *(*float64)(unsafe.Add(a, uint32(v)))
	R = base.F64_div(a9, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = R
	l = R
	goto d
e:
	if r == 1 {
		w = b + 512
		goto v
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	Fn9067(m, b+432, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = b + 432
v:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	bb = *(*float64)(unsafe.Add(a, uint32(w)))
	S = base.F64_div(bb, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = S
	n = S
	goto f
g:
	T = e
	goto h
i:
	j = aQ
	goto j
k:
	s = p
	goto l
m:
	if j == 1 {
		U = s
		goto w
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	Fn9067(m, b+432, b+112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+432))
	U = bc
w:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_mul(l, U)
	goto n
o:
	X = base.F64_add(o, o)
	u = base.F64_div(X, V)
	Y = X
	goto p
q:
	at = Fn10019(m, A, 72)
	a = m.M
	c = at
	goto r
s:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto t
}
func Fn2335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, Z, aa, ab, r, n, i, ac, s, o, j, ad, t, p, g int64
	var B, C, D, ae, u, E, F, G, af, v, H, ag, I, J, w, ah int64
	var ai, aj, ak, al, am, K, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, L int64
	var aG, b, N, aH, x, aI, O, aJ, aK, q, aL, aM, k, aN, P, aO int32
	var y, aP, Q, aQ, aR, aS, z, R, aT, S, T, U, aU, A, aV, aW int32
	var V, aX, aY, aZ, a0, a1, a2, l, a3, W, a4, X, Y, a5, a6 int32
	var a7, c, a8, d, a9, e, ba float64
	_ = aM
	f = 0
	aG = m.G0
	b = aG - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	N = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if N != 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= x {
		goto o
	}
	r = -2251799813685248
p:
	k = x
	c = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	n = int64(uint64(r)>>43) & 255
f:
	if k < 2 {
		s = -2251799813685248
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	i = *(*int64)(unsafe.Add(a, uint32(l1+aN)+176))
	if 18444492273895866367 < uint64(i) {
		goto q
	}
	y = k
	d = base.F64_reinterpret_i64(i)
	o = 1
h:
	if y < 3 {
		t = -2251799813685248
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	j = *(*int64)(unsafe.Add(a, uint32(l1+aP)+184))
	if 18444492273895866367 < uint64(j) {
		goto r
	}
	e = base.F64_reinterpret_i64(j)
	p = 1
j:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -536561673850976
	B = n + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	C = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(C) {
		goto t
	}
	D = C
u:
	u = D
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	E = o + -1
	if 3 < uint64(E) {
		goto c
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto w
	}
	G = F
x:
	v = G
l:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	H = p + -1
	if 3 < uint64(H) {
		goto d
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	I = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(I) {
		goto z
	}
	J = I
A:
	w = J
m:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn9927(m, b+240, 2, aQ+4359, b+96, aH, b+80, b+64, 4, b+112)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aS != 1 {
		V = 0
		goto B
	}
C:
	z = l1 + 64
D:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = R
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aT == R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	an = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if an == 38 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 1
G:
	A = z
H:
	ao = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aV = *(*int32)(unsafe.Add(a, _consts[48]))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aW == 1 {
		goto D
	}
	V = aV
B:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	aX = Fn9956(m, b+48, b+32, V)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aZ = Fn9958(m, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(a1)+148)) = aZ
	aw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn9957(m, b+208, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aX == 0 {
		goto I
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
J:
	m.G0 = b + 256
	return
n:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	if N == 1 {
		goto C
	}
	aK = m.G0
	q = aK - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(q))) = 33554836
	aL = *(*int32)(unsafe.Add(a, _consts[50]))
	aM = Fn9991(m, aL, 33554854, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	h = *(*int64)(unsafe.Add(a, uint32(l1+aI)+168))
	if !(18444492273895866367 < uint64(h)) {
		k = x
		c = base.F64_reinterpret_i64(h)
		n = 1
		goto f
	}
	if h&4398046511104 == 0 {
		r = h
		goto p
	}
	O = b + 192
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	k = aJ
	c = a7
	n = Z
	goto f
g:
	y = k
	d = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	o = int64(uint64(s)>>43) & 255
	goto h
q:
	if i&4398046511104 == 0 {
		s = i
		goto g
	}
	P = b + 192
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+200))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	y = aO
	d = a8
	o = ac
	goto h
i:
	e = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	p = int64(uint64(t)>>43) & 255
	goto j
r:
	if j&4398046511104 == 0 {
		t = j
		goto i
	}
	Q = b + 192
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	e = a9
	p = ad
	goto j
b:
	u = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto k
s:
	if base.F64_ge(c, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	ae = Fn9997(m, c)
	a = m.M
	u = ae
	goto k
t:
	D = 9221120237041090560
	goto u
c:
	v = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	af = Fn9997(m, d)
	a = m.M
	v = af
	goto l
w:
	G = 9221120237041090560
	goto x
d:
	w = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ag = Fn9997(m, e)
	a = m.M
	w = ag
	goto m
z:
	J = 9221120237041090560
	goto A
a:
	return
E:
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aU
	goto G
F:
	ba = *(*float64)(unsafe.Add(a, uint32(z)))
	S = base.I32_trunc_sat_f64_u(ba)
	if S != 0 {
		goto N
	}
	T = 2
O:
	*(*int32)(unsafe.Add(a, _consts[48])) = T
	if S != 0 {
		goto P
	}
	U = l1 + 48
Q:
	A = U
	goto H
N:
	T = 1
	goto O
P:
	U = z
	goto Q
I:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aD
	l = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if l == 0 {
		goto e
	}
	a3 = 0
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	if W == a3 {
		goto e
	}
	if uint32(l) < uint32(W) {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[52]))
	X = int32(uint32(l) >> 5)
	Y = a4 + X&134217472 + X&224
	aE = *(*int64)(unsafe.Add(a, uint32(Y)))
	aF = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if aE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(aF^-1) == 0 {
		goto e
	}
R:
	a5 = *(*int32)(unsafe.Add(a, _consts[53]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(l)>>9)))) = uint8(a6)
e:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto J
}
func Fn2634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, e, i, I, J, q, K, L, N, O, j, P int32
	var r, Q, R, S, g, k, T, d, s, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, t, ag, ah, ai, l, u, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, v, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var y, z, A, aQ, p, B, C, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(G-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = f + base.I32_trunc_sat_f64_u(a2)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694470791503282176
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	if q != 0 {
		goto h
	}
	K = Fn10115(m, 724544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2480208, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	if r != 0 {
		goto j
	}
	Q = Fn10115(m, 724568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2480280, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5492256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	p = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, h)
	a = m.M
	p = aQ
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn2677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, e, i, I, J, q, K, L, N, O, j, P int32
	var r, Q, R, S, g, k, T, d, s, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, t, ag, ah, ai, l, u, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, v, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var y, z, A, aQ, p, B, C, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(G-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = f + base.I32_trunc_sat_f64_u(a2)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694474708513456128
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	if q != 0 {
		goto h
	}
	K = Fn10115(m, 724992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2481072, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	if r != 0 {
		goto j
	}
	Q = Fn10115(m, 725016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2481144, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5493048)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	p = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, h)
	a = m.M
	p = aQ
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, c, x, af, i, ag, j, q, ah, y, z, A int32
	var ai, B, C, k, aj, l, r, ak, D, E, F, al, G, f, n, am int32
	var d, H, an, ao, ap, aq, ar, as, at, au, I, o, av, p, s, aw int32
	var J, K, L, ax, ay, az int32
	var e, N, aA, aB, aC, aD, aE, aF, aG, aH, t, aI, aJ, aK, aL, aM int64
	var u, aN, aO, aP, aQ, aR, aS, O, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var P, Q, R, a1, v, S, T, U, a2, w, V, W, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, X, Y, bd, be, bf, bg int64
	var bh, bi, bj, g, h, bk, Z, aa, bl, bm float64
	ab = m.G0
	b = ab - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ac-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	ae = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	x = c + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	bh = *(*float64)(unsafe.Add(a, uint32(x)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	Fn10157(m, b+352, b+240, 6328, 4032744)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto n
	}
	i = 0
o:
	if i == 0 {
		j = ae
		goto p
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ag
p:
	if j == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[62])))
	if int32(uint32(q)>>16) != j {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + ah
	z = q & 65535
	A = z << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	t = aE
	B = y + A + q&65528 + 8
q:
	C = 0
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto r
	}
	k = C
s:
	if k == 0 {
		l = C
		goto t
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aj
t:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	if l == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[63])))
	if int32(uint32(r)>>16) != l {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	D = c + ak
	E = r & 65535
	F = E << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	G = D + F + r&65528 + 8
	u = aJ
u:
	h = *(*float64)(unsafe.Add(a, uint32(G)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	f = b + 272
	n = b + 192
	am = m.G0
	d = am - 48
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H == 6 {
		goto v
	}
	if H != 33 {
		goto w
	}
	aP = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ
	Fn8721(m, d+32, d+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn8779(m, f, d)
	a = m.M
g:
	m.G0 = d + 48
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(O+-1) {
		goto x
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto h
	}
i:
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
n:
	i = base.I32_trunc_sat_f64_u(bi)
	goto o
e:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn9162(m, b+288, b+224, 453008, 4032816)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	t = aH
	B = b + 288
	goto q
r:
	k = base.I32_trunc_sat_f64_u(bj)
	goto s
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Fn9162(m, b+288, b+208, 440760, 4032888)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	G = b + 288
	u = aM
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(bk))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ap)>>4) & 1)
	goto g
w:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+320, 4)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	Fn10157(m, b+304, b+160, 376, 4032960)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn9306(m, b+288, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	P = t + -1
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
	Q = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(Q) {
		goto z
	}
	R = Q
A:
	v = R
j:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	S = u + -1
	if 3 < uint64(S) {
		goto c
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	T = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(T) {
		goto C
	}
	U = T
D:
	w = U
k:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9895(m, b+384, b+112, b+96, b+80, 2, b+256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn10157(m, b+368, b+64, 451072, 4033032)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	I = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto E
	}
	o = I
F:
	if o == 0 {
		p = I
		goto G
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = av
G:
	if p == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[64])))
	if int32(uint32(s)>>16) != p {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	J = c + aw
	K = s & 65535
	L = K << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	bm = *(*float64)(unsafe.Add(a, uint32(J+L+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bm
m:
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	bd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.G0 = b + 2448
	return
x:
	if O == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aq = Fn10003(m, b+176)
	a = m.M
	if aq == 0 {
		goto i
	}
	goto h
b:
	v = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
y:
	if base.F64_ge(g, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
H:
	a1 = Fn9997(m, g)
	a = m.M
	v = a1
	goto j
z:
	R = 9221120237041090560
	goto A
c:
	w = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto k
B:
	if base.F64_ge(h, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	a2 = Fn9997(m, h)
	a = m.M
	w = a2
	goto k
C:
	U = 9221120237041090560
	goto D
E:
	o = base.I32_trunc_sat_f64_u(bl)
	goto F
l:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn9162(m, b+288, b+48, 453000, 4033104)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, y int32
	var r, z, s, A, at, B, f, C, j, au, k, t, av, D, E, F int32
	var aw, ax, l, c, G, n, ay, o, u, az, H, I, J, aA, K, aB int32
	var aC, L, p, aD, q, v, aE, N, O, P, aF, aG int32
	var Q, aH, aI, d, aJ, aK, aL, aM, aN, aO, R, S, aP, aQ, aR, aS int64
	var w, aT, T, aU, aV, aW, aX, U, V, aY, aZ, h, a0, a1, a2, a3 int64
	var a4, a5, a6, x, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, W int64
	var X, bi, bj, Y int64
	var e, Z, bk, aa, ab, i, ac, ad, bl, bm, g, bn, bo, ae, bp, bq float64
	af = m.G0
	b = af - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ag-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	Fn10157(m, b+304, b+272, 127208, 4018848)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	if 1 < uint64(d+-1) {
		goto l
	}
	Z = float64(0)
	if base.F64_gt(e, Z)|base.F64_lt(e, Z) == 1 {
		goto e
	}
	i = e
	w = d
m:
	r = 1
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = float64(0)
	if base.F64_gt(i, ac)|base.F64_lt(i, ac) == r {
		ad = i
		T = w
		B = r
		f = z
		goto f
	}
	g = i
	h = w
	l = r
	c = z
b:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	G = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto n
	}
	n = G
o:
	if n == 0 {
		o = G
		goto p
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ay
p:
	if o == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[65])))
	if int32(uint32(u)>>16) != o {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	H = c + az
	I = u & 65535
	J = I << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	K = H + J + u&65528 + 8
	x = a3
q:
	bo = *(*float64)(unsafe.Add(a, uint32(K)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	Fn9870(m, b+2384, b+96, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = g
	if l == 0 {
		goto r
	}
	ae = float64(0)
	if base.F64_gt(g, ae)|base.F64_lt(g, ae) == 1 {
		goto h
	}
c:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2400
	return
a:
	return
f:
	C = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU == 7 {
		goto s
	}
	j = C
t:
	if j == 0 {
		k = C
		goto u
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(f+j)+6)))
	k = au
u:
	if k == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[66])))
	if int32(uint32(t)>>16) != k {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+j)+12))
	D = f + av
	E = t & 65535
	F = E << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aV
	bm = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = bm
v:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn9881(m, b+2384, b+144, b+128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = ad
	h = T
	l = B
	c = f
	goto b
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	s = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	at = Fn10003(m, b+240)
	a = m.M
	if at == s {
		g = e
		h = d
		l = s
		c = A
		goto b
	}
	ad = e
	T = d
	B = s
	f = A
	goto f
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn10157(m, b+288, b+224, 127208, 4018920)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if an != 72 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(bk))))
	ab = base.F64_convert_i32_u(ap)
y:
	y = base.F64_gt(ab, float64(0))
z:
	i = base.F64_convert_i32_u(y)
	w = 2
	goto m
l:
	if d == 0 {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[0]))
		g = e
		h = 0
		l = aj
		c = ak
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	al = Fn10003(m, b+256)
	a = m.M
	if al == 0 {
		goto w
	}
	goto e
A:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	ar = Fn10149(m, b+192, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = base.B2i32(ar == 1)
	goto z
x:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn9872(m, b+2384, b+208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = S
	if R != S {
		goto A
	}
	ab = aa
	goto y
s:
	j = base.I32_trunc_sat_f64_u(bl)
	goto t
i:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	Fn9162(m, b+2384, b+160, 444304, 4018992)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto v
n:
	n = base.I32_trunc_sat_f64_u(bn)
	goto o
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn9162(m, b+2384, b+112, 443768, 4019064)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	K = b + 2384
	x = a6
	goto q
h:
	L = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if be == 7 {
		goto B
	}
	p = L
C:
	if p == 0 {
		q = L
		goto D
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aD
D:
	if q == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[67])))
	if int32(uint32(v)>>16) != q {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	N = c + aE
	O = v & 65535
	P = O << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bf
	bq = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = bq
k:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn9881(m, b+2384, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
r:
	if h == 0 {
		goto c
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	aC = Fn10003(m, b+48)
	a = m.M
	if aC == 0 {
		goto c
	}
	goto h
B:
	p = base.I32_trunc_sat_f64_u(bp)
	goto C
j:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	Fn9162(m, b+2384, b+32, 444320, 4019136)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, g, e, j, J, K, r, L, N, O, P, p, f int32
	var s, Q, R, S, h, k, T, d, t, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, u, ag, ah, ai, l, v, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, w, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var z, A, B, aQ, q, C, D, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, i, a6, E, F float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	j = g + base.I32_trunc_sat_f64_u(a2)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694459177911713792
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	if r != 0 {
		goto h
	}
	L = Fn10115(m, 723256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(L)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2478480, b+376)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 2
	Fn9120(m, b+576, p)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = g + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	if s != 0 {
		goto j
	}
	Q = Fn10115(m, 723280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2478552, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5489592)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	A = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(A) {
		goto p
	}
	B = A
q:
	q = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if y == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	q = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
o:
	if base.F64_ge(i, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, i)
	a = m.M
	q = aQ
	goto g
p:
	B = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn3442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, f, e, q, g, J, r, K, L, N, O, j, P int32
	var s, Q, R, S, h, k, T, d, t, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, u, ag, ah, ai, l, v, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, w, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var z, A, B, aQ, p, C, D, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, i, a6, E, F float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	q = 2
	Fn9120(m, b+640, q)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = f + base.I32_trunc_sat_f64_u(a2)
	J = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4686342033319657472
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694445983772180480
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	if r != 0 {
		goto h
	}
	K = Fn10115(m, 723600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2478912, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	if s != 0 {
		goto j
	}
	Q = Fn10115(m, 723632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2478984, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5490384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	A = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(A) {
		goto p
	}
	B = A
q:
	p = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if y == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
o:
	if base.F64_ge(i, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, i)
	a = m.M
	p = aQ
	goto g
p:
	B = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn3590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var I, a, J, K, L, N, O, P, Q, R, S, T, U, V, e, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var c, ah, ai, f, g, h, i, aj, ak, j, al, am, an, ao, k, l int64
	var ap, aq, n, ar, as, at, au, d, av, aw, o, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, p, aG, aH, aI, aJ, q, aK, aL, aM, aN, r, s int64
	var aO, aP, t, aQ, aR, aS, aT, u, v, aU, aV, w int64
	var x, y, z, A, B, aW, C, D, E, F, G, H float64
	I = m.G0
	a = I - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto e
	}
	J = *(*int32)(unsafe.Add(b, _consts[6]))
	if uint32(J-(a+592)) < 131073 {
		goto e
	}
	Fn8678(m, a+592)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	c = 0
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
	ah = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ai
	Fn10157(m, a+560, a+384, 428544, 3691464)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	Fn10157(m, a+464, a+368, 101464, 3691536)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = h
	aj = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ak
	Fn9881(m, a+448, a+352, a+336)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(j+-1) {
		goto j
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+448))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto f
	}
b:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(b, uint32(l0))) = w
	m.G0 = a + 2640
	return
a:
	return
g:
	Fn10017(m, 42, 96968)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ao
	Fn10157(m, a+464, a+304, 101488, 3691608)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	ap = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aq
	Fn9881(m, a+432, a+288, a+272)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(n+-1) {
		goto k
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+432))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto h
	}
c:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aN
	Fn10157(m, a+464, a+96, 101432, 3691968)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	aO = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aP
	Fn9881(m, a+400, a+80, a+64)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(t+-1) {
		goto l
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+400))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto d
	}
	goto b
j:
	if j == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = am
	P = Fn10003(m, a+320)
	b = m.M
	if P == 0 {
		goto b
	}
	goto f
h:
	at = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = au
	Fn10157(m, a+464, a+240, 214592, 3691680)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	B = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = B
	if d == 0 {
		goto g
	}
	if d != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto g
	}
m:
	av = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	Fn10157(m, a+512, a+224, 146776, 3691752)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, _consts[0]))
	e = V + l1
	o = int64(*(*uint8)(unsafe.Add(b, uint32(e)+48)))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+512))
	aW = *(*float64)(unsafe.Add(b, uint32(e)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = aW
	ay = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = o
	az = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = az
	Fn10157(m, a+496, a+208, 99656, 3691824)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aF
	Fn9870(m, a+416, a+192, a+176, a+160)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(p+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto i
	}
	goto c
k:
	if n == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = as
	S = Fn10003(m, a+256)
	b = m.M
	if S == 0 {
		goto c
	}
	goto h
i:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aJ
	Fn10157(m, a+480, a+128, 111736, 3691896)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if 1 < uint64(q+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+480))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto c
	}
	goto b
n:
	if p == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aH
	Y = Fn10003(m, a+144)
	b = m.M
	if Y == 0 {
		goto c
	}
	goto i
o:
	if q == 0 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aL
	aa = Fn10003(m, a+112)
	b = m.M
	if aa == 0 {
		goto b
	}
	goto c
d:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aT
	Fn10157(m, a+464, a+32, 430440, 3692040)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	aU = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a))) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aV
	Fn9881(m, a+464, a+16, a)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
l:
	if t == 0 {
		goto d
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aR
	ad = Fn10003(m, a+48)
	b = m.M
	if ad != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, ac, u, c, f, ad, g, o, ae, v, w, x, af, ag int32
	var y, h, ah, i, p, ai, z, A, B, aj, ak, al, C, j, am, k int32
	var q, an, D, E, F, ao, ap, G, l, aq, n, r, ar, H, I, J int32
	var as, at, au, av, aw, ax, ay int32
	var az, aA, K, L, aB, aC, N, O, aD, aE float64
	var aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, aO, aP, t, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, P, Q, d, R, S, T int64
	var U, a3, a4, V, e, W, X, Y, Z, a5, a6 int64
	aa = m.G0
	b = aa - 2560
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ab-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ad
m:
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[76])))
	if int32(uint32(o)>>16) != g {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ae
	w = o & 65535
	x = w << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aG
	aA = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aA
n:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	if 1 < uint64(s+-1) {
		goto o
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+448))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto e
	}
f:
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	X = 4692100450592227328
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	Z = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9118(m, b+432, b+64, b+48, b+32, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn10015(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	f = base.I32_trunc_sat_f64_u(az)
	goto l
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	Fn9162(m, b+2544, b+272, 486304, 4344864)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
e:
	y = 0
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM == 7 {
		goto p
	}
	h = y
q:
	if h == 0 {
		i = y
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ah
r:
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[77])))
	if int32(uint32(p)>>16) != i {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ai
	A = p & 65535
	B = A << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aN
	aC = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aC
s:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	if 1 < uint64(t+-1) {
		goto t
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+448))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto b
	}
u:
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = 4692101550103855104
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	U = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	Fn9118(m, b+352, b+208, b+192, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn10015(m, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if s == 0 {
		goto f
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	ag = Fn10003(m, b+256)
	a = m.M
	if ag == 0 {
		goto f
	}
	goto e
p:
	h = base.I32_trunc_sat_f64_u(aB)
	goto q
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	Fn9162(m, b+2544, b+240, 486320, 4344936)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4607182418800017408
	C = 0
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto w
	}
	j = C
x:
	if j == 0 {
		k = C
		goto y
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
y:
	if k == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[78])))
	if int32(uint32(q)>>16) != k {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + an
	E = q & 65535
	F = E << 3
	*(*int64)(unsafe.Add(a, uint32(D+F+q&65528)+8)) = 4607182418800017408
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))) = uint8(ao)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4607182418800017408
	G = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto A
	}
	l = G
B:
	if l == 0 {
		n = G
		goto C
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aq
C:
	if n == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[79])))
	if int32(uint32(r)>>16) != n {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	H = c + ar
	I = r & 65535
	J = I << 3
	*(*int64)(unsafe.Add(a, uint32(H+J+r&65528)+8)) = 4607182418800017408
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))) = uint8(as)
j:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2560
	return
t:
	if t == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	ak = Fn10003(m, b+224)
	a = m.M
	if ak != 0 {
		goto u
	}
	goto b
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
	j = base.I32_trunc_sat_f64_u(aD)
	goto x
h:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn9166(m, b+2544, b+128, 486336, b+112, 4345008, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto z
A:
	l = base.I32_trunc_sat_f64_u(aE)
	goto B
i:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	Fn9166(m, b+2544, b+96, 486368, b+80, 4345080, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, ac, u, c, f, ad, g, o, ae, v, w, x, af, ag int32
	var y, h, ah, i, p, ai, z, A, B, aj, ak, al, C, j, am, k int32
	var q, an, D, E, F, ao, ap, G, l, aq, n, r, ar, H, I, J int32
	var as, at, au, av, aw, ax, ay int32
	var az, aA, K, L, aB, aC, N, O, aD, aE float64
	var aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, aO, aP, t, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, P, Q, d, R, S, T int64
	var U, a3, a4, V, e, W, X, Y, Z, a5, a6 int64
	aa = m.G0
	b = aa - 2560
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ab-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ad
m:
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[80])))
	if int32(uint32(o)>>16) != g {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ae
	w = o & 65535
	x = w << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aG
	aA = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aA
n:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	if 1 < uint64(s+-1) {
		goto o
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+448))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto e
	}
f:
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	X = 4692100450592227328
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	Z = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9118(m, b+432, b+64, b+48, b+32, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn10015(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	f = base.I32_trunc_sat_f64_u(az)
	goto l
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	Fn9162(m, b+2544, b+272, 486304, 4345152)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
e:
	y = 0
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM == 7 {
		goto p
	}
	h = y
q:
	if h == 0 {
		i = y
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ah
r:
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[81])))
	if int32(uint32(p)>>16) != i {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ai
	A = p & 65535
	B = A << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aN
	aC = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aC
s:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	if 1 < uint64(t+-1) {
		goto t
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+448))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto b
	}
u:
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = 4692102512176529408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	U = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	Fn9118(m, b+352, b+208, b+192, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn10015(m, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if s == 0 {
		goto f
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	ag = Fn10003(m, b+256)
	a = m.M
	if ag == 0 {
		goto f
	}
	goto e
p:
	h = base.I32_trunc_sat_f64_u(aB)
	goto q
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	Fn9162(m, b+2544, b+240, 486336, 4345224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4607182418800017408
	C = 0
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto w
	}
	j = C
x:
	if j == 0 {
		k = C
		goto y
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
y:
	if k == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[82])))
	if int32(uint32(q)>>16) != k {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + an
	E = q & 65535
	F = E << 3
	*(*int64)(unsafe.Add(a, uint32(D+F+q&65528)+8)) = 4607182418800017408
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))) = uint8(ao)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4607182418800017408
	G = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto A
	}
	l = G
B:
	if l == 0 {
		n = G
		goto C
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aq
C:
	if n == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[83])))
	if int32(uint32(r)>>16) != n {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	H = c + ar
	I = r & 65535
	J = I << 3
	*(*int64)(unsafe.Add(a, uint32(H+J+r&65528)+8)) = 4607182418800017408
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))) = uint8(as)
j:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2560
	return
t:
	if t == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	ak = Fn10003(m, b+224)
	a = m.M
	if ak != 0 {
		goto u
	}
	goto b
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
	j = base.I32_trunc_sat_f64_u(aD)
	goto x
h:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn9166(m, b+2544, b+128, 486320, b+112, 4345296, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto z
A:
	l = base.I32_trunc_sat_f64_u(aE)
	goto B
i:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	Fn9166(m, b+2544, b+96, 486368, b+80, 4345368, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, e, h, c, i, R, S, j, T, U int32
	var V, k, W, X, Y, Z, l, aa, ab, ac, n, ad, ae, af, ag int32
	var d, o, ah, ai, p, q, aj, ak, al, am, r, an, ao, s, t, ap int64
	var aq, u, v, ar, as, w, x, at, au, y, z, av, aw, A, B, ax int64
	var ay, C, D, E, az, f, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, F, G, aO, aP int64
	var H, I, aQ, aR, g, J, aS float64
	K = m.G0
	b = K - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(L-(b+608)) < 131073 {
		goto f
	}
	Fn8678(m, b+608)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(o+-1) {
		goto g
	}
	H = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto e
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	Fn10157(m, b+592, b+368, 97528, 2654664)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = h + base.I32_trunc_sat_f64_u(aQ)
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	switch i + -22 {
	case 0:
		goto i
	case 1:
		goto a
	case 2:
		goto j
	default:
	}
	if i != 15 {
		goto a
	}
	if e != 195 {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = R
l:
	switch j&65535 + -69 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto o
	}
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2656
	return
d:
	return
e:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if o == 0 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	O = Fn10003(m, b+384)
	a = m.M
	if O != 0 {
		goto h
	}
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(D == 0) == 0 {
		goto q
	}
	g = float64(1)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = g
	J = float64(0)
	if base.F64_gt(g, J)|base.F64_lt(g, J) != 0 {
		goto s
	}
	n = h + l1
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aS
	E = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn10157(m, b+560, b+160, 6328, 2654736)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn9876(m, b+416, b+144, b+128, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
s:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto t
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
m:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	C = 4681725458872532992
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	ac = Fn10130(m, b+192, b+176)
	a = m.M
	if ac == 0 {
		goto a
	}
	goto b
j:
	if e != 195 {
		goto u
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = Y
v:
	switch l&65535 + -69 {
	case 0:
		goto w
	default:
		goto a
	case 4:
		goto x
	}
i:
	if e != 195 {
		goto y
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = U
z:
	switch k&65535 + -69 {
	case 0:
		goto A
	default:
		goto a
	case 4:
		goto B
	}
k:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = S
	goto l
n:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	an = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	s = 4681932167058554880
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	T = Fn10130(m, b+224, b+208)
	a = m.M
	if T == 0 {
		goto a
	}
	goto b
y:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = V
	goto z
A:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	ar = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	w = 4681715013512069120
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	X = Fn10130(m, b+288, b+272)
	a = m.M
	if X == 0 {
		goto a
	}
	goto b
B:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	u = 4681920072430649344
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	W = Fn10130(m, b+256, b+240)
	a = m.M
	if W == 0 {
		goto a
	}
	goto b
u:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = Z
	goto v
w:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	A = 4681721610581835776
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ab = Fn10130(m, b+352, b+336)
	a = m.M
	if ab != 0 {
		goto b
	}
	goto a
x:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	y = 4681926119744602112
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	aa = Fn10130(m, b+320, b+304)
	a = m.M
	if aa == 0 {
		goto a
	}
	goto b
q:
	aR = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(D == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aR) == 0))
	goto r
t:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn4514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var A, a, B, C, D, E, F, G, H, I, J, d, K, L, N, O int32
	var P, Q, k, f, R, S, T, U, V int32
	var c, W, X, Y, Z, aa, ab, ac, ad, g, h, ae, af, ag, ah, ai int64
	var aj, l, ak, al, am, an, n, o, ao, e, p, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, q, aA, aB, r, s, i, j, aC, aD, aE int64
	var aF, aG, aH, t, u, aI, aJ, aK, aL, aM, aN, aO, aP, v, w, aQ int64
	var aR, x int64
	var aS, aT, aU, aV, y, z float64
	A = m.G0
	a = A - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, _consts[6]))
	if uint32(B-(a+672)) < 131073 {
		goto d
	}
	Fn8678(m, a+672)
	b = m.M
	C = m.ExcPending
	if C != 0 {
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
	W = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = X
	Fn10157(m, a+640, a+416, 214592, 4542072)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Z
	Fn10157(m, a+624, a+400, 368, 4542144)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ad
	Fn10157(m, a+608, a+384, 268120, 4542216)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	Fn10157(m, a+592, a+368, 433120, 4542288)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aj
	Fn9870(m, a+608, a+352, a+336, a+320)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if l == 0 {
		goto b
	}
	if l != 7 {
		goto e
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto b
	}
e:
	ak = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = an
	Fn10157(m, a+464, a+304, 183536, 4542360)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = o
	J = *(*int32)(unsafe.Add(b, _consts[0]))
	d = J + l1
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ao
	aT = *(*float64)(unsafe.Add(b, uint32(d)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = aT
	Fn9120(m, a+528, 2)
	b = m.M
	aU = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = aU
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	p = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	ap = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	ar = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	at = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	Fn9876(m, a+496, a+288, a+272, a+256, a+240)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = az
	Fn4509(m, a+560, a+224, a+208, a+192)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if q == 0 {
		goto b
	}
	if q != 7 {
		goto f
	}
	aV = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto b
	}
f:
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aB
	Fn10157(m, a+464, a+176, 268120, 4542432)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = r
	Fn10157(m, a+464, a+160, 317016, 4542504)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	Fn10157(m, a+576, a+144, 433120, 4542576)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aH
	Fn9870(m, a+480, a+128, a+112, a+96)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+608))
	t = *(*int64)(unsafe.Add(b, uint32(a)+488))
	z = *(*float64)(unsafe.Add(b, uint32(a)+480))
	u = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if u != 1 {
		goto g
	}
	if t != 1 {
		goto b
	}
	if base.F64_eq(y, z) != 0 {
		goto c
	}
b:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	m.G0 = a + 2720
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = *(*int32)(unsafe.Add(b, uint32(a)+568))
	if T == 0 {
		goto h
	}
	v = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = v
	w = 2
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = w
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aR
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn9166(m, a+464, a+16, 592880, a, 4542648, 1)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	k = base.I32_wrap_i64(t)
	f = base.I32_wrap_i64(u)
	if f&-129 != 67 {
		goto i
	}
	if k&-129 == 67 {
		goto j
	}
i:
	if f != k {
		goto b
	}
	if f != 4 {
		goto k
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aL
	R = Fn10146(m, a+80, a+64)
	b = m.M
	if R == 0 {
		goto c
	}
	goto b
j:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aP
	S = Fn10130(m, a+48, a+32)
	b = m.M
	if S == 0 {
		goto b
	}
	goto c
k:
	if base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(z) {
		goto c
	}
	goto b
	goto b
}
func Fn4758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, u, d, e, f, P, g, s, Q, v, w, x, R int32
	var S, h, T, y, z, U, V, A, t, i, W, j, k, B, X, l int32
	var Y, Z, C, aa, ab, ac, ad int32
	var c, D, ae, af, ag, E, F, ah, ai, aj, ak, n, G, al, am, an int64
	var ao, ap, H, aq, I, ar, as, at, o, au, av, aw, ax, p, ay, az int64
	var J, aA, aB, aC, q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ int64
	var K, aR, aS, aT, aU, aV, r, aW float64
	L = m.G0
	b = L - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(N-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	K = *(*float64)(unsafe.Add(a, uint32(e)+72))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = K
	if D == 7 {
		goto d
	}
	f = u
e:
	if f == 0 {
		g = u
		goto f
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = P
f:
	if g == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[86])))
	if int32(uint32(s)>>16) != g {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	v = d + Q
	w = s & 65535
	x = w << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	aR = *(*float64)(unsafe.Add(a, uint32(v+x+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aR
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + S
	aS = *(*float64)(unsafe.Add(a, uint32(h)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aS
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	aT = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aT
	Fn9120(m, b+608, 2)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aU
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	al = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	an = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	Fn9876(m, b+576, b+336, b+320, b+304, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 0
	z = Fn10106(m, y, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+z))) = y
	aV = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aV
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	Fn10157(m, b+544, b+272, 430584, 5787096)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = r
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	Fn9212(m, b+464, b+256, b+240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	t = Fn10049(m, A, 72)
	a = m.M
	i = d + t
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = -536561673518376
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(t)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	Fn9301(m, b+464, b+224, b+208)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = Fn10049(m, A, 72)
	a = m.M
	k = d + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn10109(m, j, B, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(j)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn9301(m, b+464, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn9120(m, b+528, 2)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+528))
	l = d + base.I32_trunc_sat_f64_u(aW)
	Y = 72
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = r
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Z)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	if C != 0 {
		goto h
	}
	aa = Fn10115(m, 836328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aa)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	Fn9394(m, b+464, b+144, 2530536, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn9876(m, b+512, b+112, b+96, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		m.G0 = b + 2768
		return
	}
a:
	return
d:
	f = base.I32_trunc_sat_f64_u(K)
	goto e
c:
	af = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	Fn9162(m, b+560, b+352, 316032, 5787024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(C)
	goto i
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, d, g, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, i, e, W, f, h, X, j, k, l, Y, Z, n int32
	var aa, ab, ac int32
	var c, o, ad, ae, af, p, q, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, r, ay, az, aA, aB, s, t int64
	var u, v, aC, aD, aE, aF, w, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, x, y, z, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var A, a2, B, C, D, a3, a4, a5, a6 float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(F-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	A = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = d + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	Fn10157(m, b+528, b+400, 376, 3208704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	Fn8763(m, b+432, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4688381902267088896
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn9218(m, b+512, b+368, b+352, b+336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn9876(m, l0, b+320, b+304, b+288, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	Fn10157(m, b+560, b+256, 97528, 3208776)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	N = Fn10129(m, b+240, 97960, 17)
	a = m.M
	if N == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn10157(m, b+544, b+224, 127912, 3208848)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(r+-1) {
		goto i
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+544))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto d
	}
b:
	m.G0 = b + 2640
	return
a:
	return
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	Fn10157(m, b+2624, b+192, 131176, 3208920)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn10157(m, b+2624, b+176, 128016, 3208992)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	Fn10157(m, b+496, b+160, 127912, 3209064)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	Fn10157(m, b+2624, b+144, 128016, 3209136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aG != 1 {
		goto e
	}
	if w != 1 {
		goto e
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_lt(a3, D) != 0 {
		goto f
	}
	goto b
i:
	if r == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	P = Fn10003(m, b+208)
	a = m.M
	if P == 0 {
		goto b
	}
	goto d
f:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	i = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = W
l:
	if f == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[88])))
	if int32(uint32(h)>>16) != f {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + X
	k = h & 65535
	l = k << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aO
	a5 = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = a5
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	n = d + Z
	a6 = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a6
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	Fn10157(m, b+464, b+80, 275920, 3209280)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	Fn10157(m, b+448, b+64, 127912, 3209352)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn9876(m, b+2624, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	U = Fn10149(m, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != -1 {
		goto b
	}
	goto f
j:
	e = base.I32_trunc_sat_f64_u(a4)
	goto k
g:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn9162(m, b+2624, b+96, 245448, 3209208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, g, e, j, J, K, r, L, N, O, P, p, f int32
	var s, Q, R, S, h, k, T, d, t, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, u, ag, ah, ai, l, v, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, w, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var z, A, B, aQ, q, C, D, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, i, a6, E, F float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	j = g + base.I32_trunc_sat_f64_u(a2)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694459177911713792
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	if r != 0 {
		goto h
	}
	L = Fn10115(m, 723184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(L)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2478336, b+376)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 2
	Fn9120(m, b+576, p)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = g + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	if s != 0 {
		goto j
	}
	Q = Fn10115(m, 723224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2478408, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5489520)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	A = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(A) {
		goto p
	}
	B = A
q:
	q = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if y == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	q = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
o:
	if base.F64_ge(i, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, i)
	a = m.M
	q = aQ
	goto g
p:
	B = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var E, a, F, G, d, H, I, J, K, L, N, O, e, P, Q, f int32
	var R, S, g, T, U, V int32
	var c, h, i, W, X, Y, Z, j, k, aa, ab, l, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, n, am, an, o, ao, ap, p, aq, ar, q int64
	var r, as, at, s, au, av, t, aw, ax, u, v, ay, az, aA, aB, w int64
	var aC, aD, x, aE, aF, y, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP int64
	var aQ, A, B, C, D, aR, aS, aT float64
	E = m.G0
	a = E - 2624
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto g
	}
	F = *(*int32)(unsafe.Add(b, _consts[6]))
	if uint32(F-(a+576)) < 131073 {
		goto g
	}
	Fn8678(m, a+576)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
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
	d = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if d < 6 {
		goto c
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aQ) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = h
	i = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i
	W = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	Fn9293(m, a+544, a+336, a+320)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	k = 4692723323929362432
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = j
	aa = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ab
	Fn9233(m, a+560, a+304, a+288)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if 1 < uint64(l+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(b, uint32(l4)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(a)+568))
	if g < 6 {
		goto d
	}
	aT = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aT) == 0) != 0 {
		goto d
	}
	if g|128 == 195 {
		goto d
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = w
	aC = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	x = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	Fn9293(m, a+528, a+80, a+64)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
k:
	y = 4692706968693899264
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	aG = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aH
	Fn9233(m, a+448, a+48, a+32)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aJ
l:
	V = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if V == 0 {
		goto m
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aN
	Fn10004(m, l0, a+16, a)
	b = m.M
n:
	m.G0 = a + 2624
	return
a:
	return
c:
	Y = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = Z
	goto i
h:
	K = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if K != 9 {
		goto o
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = af
	Fn9492(m, a+448, a+240)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ah
p:
	n = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(n+-1) {
		goto q
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+544))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto b
	}
r:
	e = *(*int32)(unsafe.Add(b, uint32(a)+568))
	if e < 6 {
		goto e
	}
	aR = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aR) == 0) != 0 {
		goto e
	}
	if e|128 == 195 {
		goto e
	}
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = o
	ao = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ap
	p = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = o
	Fn9293(m, a+528, a+208, a+192)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
s:
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = q
	r = 4692706693815992320
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q
	as = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = at
	Fn9233(m, a+512, a+176, a+160)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+520))
	if f < 6 {
		goto f
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+512))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aS) == 0) != 0 {
		goto f
	}
	if f|128 == 195 {
		goto f
	}
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	au = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = av
	t = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	Fn9293(m, a+496, a+144, a+128)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
t:
	u = 4692706831254945792
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = v
	ay = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	Fn9233(m, a+448, a+112, a+96)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aB
	goto l
j:
	if l == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ad
	J = Fn10003(m, a+272)
	b = m.M
	if J == 0 {
		goto b
	}
	goto h
o:
	ai = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aj
	Fn10157(m, a+448, a+256, 49360, 4453872)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = al
	goto p
q:
	if n == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = an
	O = Fn10003(m, a+224)
	b = m.M
	if O == 0 {
		goto b
	}
	goto r
e:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ar
	goto s
f:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ax
	goto t
d:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aF
	goto k
m:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aP
	goto n
}
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, J, q, c, f, K, g, o, L, r, s, t int32
	var N, O, P, Q, R, h, i, u, S, T, U, v, d, j, V, k int32
	var p, W, w, x, y, X, Y, Z, aa, ab, l, n, z, A, ac, ad int32
	var ae int32
	var e, af, ag, ah, ai, aj, ak, al, am, B, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, C, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, D, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, E, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg float64
	F = m.G0
	b = F - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(G-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	Fn10157(m, b+512, b+400, 715680, 5480232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	J = Fn10129(m, b+384, 715584, 3)
	a = m.M
	if J == 0 {
		goto f
	}
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto g
	}
	f = q
h:
	if f == 0 {
		g = q
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = K
i:
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[91])))
	if int32(uint32(o)>>16) != g {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + L
	s = o & 65535
	t = s << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	bc = *(*float64)(unsafe.Add(a, uint32(r+t+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bc
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	if base.I32_wrap_i64(B) != 72 {
		goto k
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+496))
	O = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bd))+12))
	if O == 0 {
		goto l
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	Fn10157(m, b+480, b+288, 111680, 5480376)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	Fn9870(m, b+448, b+272, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 2576
	return
a:
	return
f:
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto m
	}
	j = v
n:
	if j == 0 {
		k = v
		goto o
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = V
o:
	if k == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[92])))
	if int32(uint32(p)>>16) != k {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	w = d + W
	x = p & 65535
	y = x << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	bf = *(*float64)(unsafe.Add(a, uint32(w+y+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bf
p:
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	if base.I32_wrap_i64(D) != 72 {
		goto q
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	Y = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bg))+12))
	if Y == 0 {
		goto r
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn10157(m, b+480, b+96, 111680, 5480520)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	Fn9870(m, b+448, b+80, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
g:
	f = base.I32_trunc_sat_f64_u(bb)
	goto h
d:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	Fn9162(m, b+448, b+368, 720848, 5480304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	Fn10157(m, b+464, b+352, 111680, 6291096)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	Fn9870(m, b+448, b+336, b+320, b+304)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
l:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	h = Fn10049(m, R, 72)
	a = m.M
	i = c + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn10109(m, h, u, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(h)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	Fn9301(m, b+448, b+208, b+192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	j = base.I32_trunc_sat_f64_u(be)
	goto n
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn9162(m, b+448, b+176, 243488, 5480448)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto p
q:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn10157(m, b+464, b+160, 111680, 6291168)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	Fn9870(m, b+448, b+144, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	l = Fn10049(m, ab, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	z = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn10109(m, l, A, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn9301(m, b+448, b+z, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, f, e, q, g, J, r, K, L, N, O, j, P int32
	var s, Q, R, S, h, k, T, d, t, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, u, ag, ah, ai, l, v, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, w, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var z, A, B, aQ, p, C, D, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, i, a6, E, F float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	q = 2
	Fn9120(m, b+640, q)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = f + base.I32_trunc_sat_f64_u(a2)
	J = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4687627912168341504
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694445983772180480
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	if r != 0 {
		goto h
	}
	K = Fn10115(m, 726040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2482944, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	if s != 0 {
		goto j
	}
	Q = Fn10115(m, 726072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2483016, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5496288)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	A = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(A) {
		goto p
	}
	B = A
q:
	p = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if y == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
o:
	if base.F64_ge(i, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, i)
	a = m.M
	p = aQ
	goto g
p:
	B = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, c, g, e, T, U, p, h, V, i, n, W, q int32
	var r, s, X, Y, Z, aa, t, ab, u, f, ac, ad, v, ae, af, ag int32
	var ah, ai, aj, ak, w, j, al, k, o, am, x, y, z, an, ao, ap int32
	var d, A, B, C, D, aq, ar, as, at, au, av, E, F, G, aw, ax int64
	var H, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, I, aL int64
	var aM, aN, aO, aP, aQ, J, K, aR, aS, aT, aU, l, aV, aW, L int64
	var aX, aY, aZ, a0, N, a1, a2, a3, a4, a5, O, P, a6, a7 float64
	Q = m.G0
	b = Q - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(R-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 5)
	a = m.M
	e = c + g
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = aX
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, g)
	a = m.M
h:
	aY = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aY
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aZ
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	a0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = a0
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto k
	}
	Fn10056(m, g)
	a = m.M
k:
	T = Fn10115(m, 309224)
	a = m.M
	U = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(U)
	N = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = N
	Fn10056(m, g)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	p = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto l
	}
	h = p
m:
	if h == 0 {
		i = p
		goto n
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = V
n:
	if i == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[97])))
	if int32(uint32(n)>>16) != i {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	q = c + W
	r = n & 65535
	s = r << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	a2 = *(*float64)(unsafe.Add(a, uint32(q+s+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a2
o:
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	Y = Fn10115(m, 309304)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+Z)))
	t = c + aa
	a3 = *(*float64)(unsafe.Add(a, uint32(t)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a3
	G = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	Fn10157(m, b+288, b+224, 302192, 3577488)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	u = 4
	Fn9120(m, b+320, u)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = c + base.I32_trunc_sat_f64_u(a5)
	ac = 584
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(ac)
	ad = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	if v != 0 {
		goto p
	}
	ae = Fn10115(m, 309336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ae)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	Fn9394(m, b+288, b+208, 2224680, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	Fn9876(m, b+288, b+176, b+160, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = Fn10113(m, ah+2372, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(ai)
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn10157(m, b+384, b+112, 135424, 3578208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(I+-1) {
		goto r
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+384))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto d
	}
e:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9881(m, b+288, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
s:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2448
	return
a:
	return
l:
	h = base.I32_trunc_sat_f64_u(a1)
	goto m
c:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	Fn9162(m, b+288, b+240, 303880, 3577416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto q
d:
	w = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto t
	}
	j = w
u:
	if j == 0 {
		k = w
		goto v
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = al
v:
	if k == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[99])))
	if int32(uint32(o)>>16) != k {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	x = c + am
	y = o & 65535
	z = y << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	a7 = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a7
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	Fn9870(m, b+288, b+64, b+48, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto s
r:
	if I == 0 {
		goto e
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	ak = Fn10003(m, b+96)
	a = m.M
	if ak == 0 {
		goto e
	}
	goto d
t:
	j = base.I32_trunc_sat_f64_u(a6)
	goto u
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn9162(m, b+288, b+80, 308296, 3578280)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, f, e, q, g, J, r, K, L, N, O, j, P int32
	var s, Q, R, S, h, k, T, d, t, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, u, ag, ah, ai, l, v, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, w, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var z, A, B, aQ, p, C, D, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, i, a6, E, F float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	q = 2
	Fn9120(m, b+640, q)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = f + base.I32_trunc_sat_f64_u(a2)
	J = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694485360032350208
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694445983772180480
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	if r != 0 {
		goto h
	}
	K = Fn10115(m, 726232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2483376, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	if s != 0 {
		goto j
	}
	Q = Fn10115(m, 726264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2483448, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5496648)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	A = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(A) {
		goto p
	}
	B = A
q:
	p = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if y == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
o:
	if base.F64_ge(i, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, i)
	a = m.M
	p = aQ
	goto g
p:
	B = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn6897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, L, d, e, N, O, l, f, P, g, j, Q, n, o int32
	var p, R, S, q, h, T, i, k, U, r, s, t, V, W, X, Y int32
	var Z, aa, ab, ac, ad int32
	var c, u, ae, af, ag, v, ah, ai, aj, ak, al, am, an, ao, w, x int64
	var y, z, ap, aq, ar, as, at, au, A, B, av, aw, C, ax, ay, D int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, E int64
	var a3, F, G, a4, a5, a6, a7, a8, H, I float64
	J = m.G0
	b = J - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(K-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a3
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	Fn9870(m, b+480, b+400, b+384, b+368)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(v+-1) {
		goto j
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto b
	}
d:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a8
	if C != 6 {
		goto k
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn8778(m, b+416, b+144)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(D+-1) {
		goto l
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+416))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto e
	}
f:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn9870(m, b+528, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto m
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
n:
	m.G0 = b + 2624
	return
a:
	return
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	l = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if al == 7 {
		goto o
	}
	f = l
p:
	if f == 0 {
		g = l
		goto q
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = P
q:
	if g == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[104])))
	if int32(uint32(j)>>16) != g {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	n = d + Q
	o = j & 65535
	p = o << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	a5 = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a5
r:
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	y = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	Fn9870(m, b+448, b+320, b+304, b+288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ar == 7 {
		goto s
	}
	h = q
t:
	if h == 0 {
		i = q
		goto u
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = T
u:
	if i == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[105])))
	if int32(uint32(k)>>16) != i {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	r = d + U
	s = k & 65535
	t = s << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	a7 = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a7
v:
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn9881(m, b+448, b+256, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
j:
	if v == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	O = Fn10003(m, b+352)
	a = m.M
	if O != 0 {
		goto d
	}
	goto b
o:
	f = base.I32_trunc_sat_f64_u(a4)
	goto p
h:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	Fn9162(m, b+448, b+336, 444072, 3926472)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto r
s:
	h = base.I32_trunc_sat_f64_u(a6)
	goto t
i:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	Fn9162(m, b+448, b+272, 444040, 3926544)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto v
k:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn10157(m, b+496, b+224, 96720, 6224136)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	Fn9876(m, b+544, b+208, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
e:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	Fn10157(m, b+512, b+112, 96720, 3928056)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Fn9876(m, b+528, b+96, b+80, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
l:
	if D == 0 {
		goto f
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	X = Fn10003(m, b+128)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
m:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto n
}
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, e, i, I, J, q, K, L, N, O, j, P int32
	var r, Q, R, S, g, k, T, d, s, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, t, ag, ah, ai, l, u, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, v, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var y, z, A, aQ, p, B, C, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(G-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = f + base.I32_trunc_sat_f64_u(a2)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694484810276536320
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	if q != 0 {
		goto h
	}
	K = Fn10115(m, 726168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2483232, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	if r != 0 {
		goto j
	}
	Q = Fn10115(m, 726192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2483304, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5496576)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	p = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, h)
	a = m.M
	p = aQ
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn7112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, e, d, c, C, h, D, E, F, i, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, j, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int32
	var k, l, n, ae, af, ag, ah, ai, aj, ak, al, am, o, an, f, g int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, p, q, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var r, s, t, u, v, w, x, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, y int64
	var a6, a7, a8, a9 float64
	z = m.G0
	b = z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(A-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a6
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	h = e + C
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[110]))))
	a7 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	Fn10157(m, b+480, b+400, 127168, 5836560)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn9876(m, b+512, b+384, b+368, b+352, b+336)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e + F
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2816)))
	a8 = *(*float64)(unsafe.Add(a, uint32(i)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Fn10157(m, b+512, b+320, 127168, 5836632)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	Fn9876(m, b+512, b+304, b+288, b+272, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn10157(m, b+496, b+240, 677592, 5836704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if J == 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	Fn9166(m, b+448, b+224, 123520, b+208, 5836776, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	Fn10157(m, b+448, b+192, 677592, 5836848)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	Fn9557(m, b+448, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	O = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if O == 0 {
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn9166(m, b+464, b+160, 149184, b+144, 5836920, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	Fn10157(m, b+512, b+128, 677592, 5836992)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9551(m, b+448, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	t = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn8869(m, b+448, b+96, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = a9
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	T = 0
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	U = Fn10113(m, j+7118, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(U)
	V = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if V == T {
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	Fn9166(m, b+448, b+48, 839128, b+32, 5837280, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	X = Fn10113(m, j+7119, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(X)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if Y == 0 {
		goto h
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+448, b+16, 511752, b, 5837568, 1)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2576
		return
	}
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	Fn10017(m, 42, 96824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, f, j, e, d, k, l, J, K, L, N, O, P int32
	var n, o, Q, R, S, T, U, g, h, p, V, W, X, Y, Z, aa int32
	var ab, ac, ad int32
	var c, q, r, s, ae, t, u, af, ag, ah, ai, aj, ak, al, am, v int64
	var w, x, y, an, ao, z, ap, aq, A, B, i, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, C, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, D, E, aP, aQ, aR, aS, F int64
	var aT, aU, aV, aW, aX float64
	G = m.G0
	b = G - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 3
	e = Fn10114(m, l1, j)
	a = m.M
	d = f + e
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aT
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(j) {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aU
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(k)
	l = f + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[112]))))
	aV = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	Fn10157(m, b+512, b+384, 127168, 5556120)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	Fn9876(m, b+448, b+368, b+352, b+336, b+320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn10157(m, b+544, b+304, 725056, 5556192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn8869(m, b+448, b+288, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+448))
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aW
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	Fn10157(m, b+448, b+240, 721928, 5556264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn10157(m, b+528, b+224, 747752, 5556336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	if i == 0 {
		goto d
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+512))
	n = base.I32_trunc_sat_f64_u(aX)
	if i != 7 {
		goto h
	}
	if n == 0 {
		goto d
	}
h:
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = Fn10113(m, o+6143, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(Q)
	if base.I32_wrap_i64(i) != 72 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+n)+12))
	if R == 0 {
		goto j
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn10157(m, b+480, b+144, 111680, 5556696)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	Fn9870(m, b+448, b+128, b+112, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn10157(m, b+448, b+32, 721928, 5556768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	Z = Fn10113(m, o+6144, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aa == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9166(m, b+496, b+16, 721656, b, 5557776, 1)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		*(*int64)(unsafe.Add(a, uint32(l0))) = F
		m.G0 = b + 2608
		return
	}
a:
	return
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	Fn10157(m, b+464, b+208, 111680, 6299160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn9870(m, b+448, b+192, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	g = Fn10049(m, U, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn10109(m, g, p, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(g)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn9301(m, b+448, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, v, ah, l int32
	var i, w, n, o, c, x, ai, aj, y, ak, al, am, an, ao, z, ap int32
	var j, aq, ar, as, at, A, au, av int32
	var d, B, aw, ax, C, e, ay, az, aA, aB, aC, p, aD, D, aE, E int64
	var F, aF, aG, aH, aI, f, aJ, q, G, aK, aL, r, aM, aN, s, g int64
	var H, I, aO, aP, h, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, J int64
	var K, L, N, a0, a1, a2 int64
	var O, a3, P, Q, R, a4, a5, a6, S, a7, t, u, T, U, k, a8 float64
	V = m.G0
	b = V - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(W-(b+512)) < 131073 {
		goto h
	}
	Fn8678(m, b+512)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	Fn9878(m, b+480, b+288, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[114]))
	if Z != 0 {
		O = float64(87744)
		goto j
	}
	aa = Fn9340(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	O = base.F64_convert_i32_u(aa)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = O
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	Fn9128(m, b+496, b+256, b+240, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ad != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(a3))))
	P = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = P
	R = P
l:
	if base.F64_ne(R, float64(0)) != 0 {
		goto c
	}
m:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	A = at + l1
	a8 = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a8
	K = 4692058806589325312
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	Fn7980(m, b+352, b+32, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn10015(m, b)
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
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	v = 0
	F = D & 4294967295
	if F == 72 {
		l = v
		goto n
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	Fn9115(m, b+464, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	Fn10116(m, b+160)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	l = base.I32_trunc_sat_f64_u(a4)
n:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = base.I32_trunc_sat_f64_u(a5)
	n = i + w
	o = i + l
	c = v
o:
	if F != 72 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x <= c {
		goto d
	}
	if uint32(x) <= uint32(c) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ai) <= uint32(c) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+aj+c<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto q
	}
	t = base.F64_reinterpret_i64(f)
	r = 1
i:
	j = c + 1
	k = t
	h = r
e:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn7985(m, b+368, l1, b+80, b+64, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = j
	goto o
r:
	if base.I32_wrap_i64(p) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto m
	}
	goto c
k:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn9872(m, b+368, b+192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	Q = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if p != 1 {
		goto r
	}
	R = Q
	goto l
d:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aV != 0 {
		goto s
	}
	if l == 0 {
		goto t
	}
s:
	Fn10117(m)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn9116(m, b+368, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
t:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto u
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
v:
	m.G0 = b + 2560
	return
p:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn9207(m, b+368, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	u = *(*float64)(unsafe.Add(a, uint32(b)+368))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(am) < 3 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(an) <= 2 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+ao)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(I+-1) {
		goto x
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		j = c
		k = u
		h = s
		goto e
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(w)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	aK = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	Fn9424(m, b+368, b+96, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	t = a7
	r = aL
	goto i
q:
	if f&4398046511104 == 0 {
		goto y
	}
	y = b + 368
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	S = a6
	q = aJ
z:
	if base.I32_wrap_i64(q) != 0 {
		t = S
		r = q
		goto i
	}
	goto b
y:
	S = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	q = int64(uint64(f)>>43) & 255
	goto z
f:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	goto g
w:
	if g&4398046511104 != 0 {
		z = b + 304
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
x:
	if I == 0 {
		j = c
		k = u
		h = s
		goto e
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	ap = Fn10003(m, b+128)
	a = m.M
	if ap != 0 {
		goto d
	}
	j = c
	k = u
	h = s
	goto e
u:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto v
}
func Fn8170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, d, g, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, i, e, W, f, h, X, j, k, l, Y, Z, n int32
	var aa, ab, ac int32
	var c, o, ad, ae, af, p, q, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, r, ay, az, aA, aB, s, t int64
	var u, v, aC, aD, aE, aF, w, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, x, y, z, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var A, a2, B, C, D, a3, a4, a5, a6 float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(F-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	A = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = d + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	Fn10157(m, b+528, b+400, 376, 3611760)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	Fn8763(m, b+432, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4688381902267088896
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn9218(m, b+512, b+368, b+352, b+336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn9876(m, l0, b+320, b+304, b+288, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	Fn10157(m, b+560, b+256, 97528, 3611832)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	N = Fn10129(m, b+240, 97960, 17)
	a = m.M
	if N == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn10157(m, b+544, b+224, 127912, 3611904)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(r+-1) {
		goto i
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+544))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto d
	}
b:
	m.G0 = b + 2640
	return
a:
	return
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	Fn10157(m, b+2624, b+192, 131176, 3611976)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn10157(m, b+2624, b+176, 128016, 3612048)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	Fn10157(m, b+496, b+160, 127912, 3612120)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	Fn10157(m, b+2624, b+144, 128016, 3612192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aG != 1 {
		goto e
	}
	if w != 1 {
		goto e
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_lt(a3, D) != 0 {
		goto f
	}
	goto b
i:
	if r == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	P = Fn10003(m, b+208)
	a = m.M
	if P == 0 {
		goto b
	}
	goto d
f:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	i = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = W
l:
	if f == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[115])))
	if int32(uint32(h)>>16) != f {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + X
	k = h & 65535
	l = k << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aO
	a5 = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = a5
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	n = d + Z
	a6 = *(*float64)(unsafe.Add(a, uint32(n)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a6
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	Fn10157(m, b+464, b+80, 302864, 3612336)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	Fn10157(m, b+448, b+64, 127912, 3612408)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn9876(m, b+2624, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	U = Fn10149(m, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != -1 {
		goto b
	}
	goto f
j:
	e = base.I32_trunc_sat_f64_u(a4)
	goto k
g:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn9162(m, b+2624, b+96, 245448, 3612264)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, h, n, N, O, aM, P, Q, R, aN, S, o, T, p, U int32
	var V, W, X, Y, Z, q, aO, aa, ab, r, e, s, aP, t, ac, u int32
	var aQ, ad, ae, v, af, b, aR, ag, c, i, ah, w, x, y, j, ai int32
	var aj, f, ak, al, am, an, ao, ap, z, aq, A, ar, as, at, au, av int32
	var aw, B, aS, ax, ay, C, g, D, aT, E, az, F, aU, aA, aB, G int32
	var aC, d, H, I, k, aV, aD, aE, aW, aF, aG, aH, aX, aY, l, aI int32
	var aJ, J, aK, aL int64
	if l1 != 0 {
		goto f
	}
	K = 0
	if l0 == K {
		aI = K
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	L = int32(1) << (uint(base.I32_wrap_i64(aJ)) % 32)
	h = l0 - L
	n = int32(int64(base.I32_wrap_i64(int64(uint64(aJ)>>5))) + int64(L))
	if 32768 < uint32(n+4) {
		goto g
	}
	N = 32 - base.I32_clz(n+3)
	O = N & 65535 << 2
	aM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120]))) = h
	return 0
d:
	return aI
f:
	if l0 != 0 {
		goto h
	}
	S = l1 + 20
	if uint32(S) < uint32(l1+16) {
		goto i
	}
	o = S
j:
	T = 16
	if uint32(T) < uint32(o) {
		goto k
	}
	p = T
l:
	U = base.I32_clz(p + -1)
	if U != 0 {
		goto m
	}
	af = 0
n:
	b = af
a:
	if b == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l1)<<5 | 4
	return b + 16
g:
	P = 16
	Q = 32 - base.I32_clz(int32(uint32(n+65543)>>(uint(P)%32))+-1)
	R = Q & 65535 << 2
	aN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[118]))) = h
	return 0
h:
	J = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	ag = base.I32_wrap_i64(J)
	c = int32(1) << (uint(ag) % 32)
	i = int32(int64(c) + int64(l1))
	ah = i + 4
	if uint32(ah) < uint32(i) {
		goto p
	}
	w = ah
q:
	if uint32(c) < uint32(w) {
		goto r
	}
	x = c
s:
	y = base.I32_wrap_i64(int64(uint64(J) >> 5))
	j = int32(int64(y) + int64(c))
	ai = 32 - base.I32_clz(j+3)
	aj = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(ai)&65535) % 64))
	f = l0 - c
	ak = j + 4
	if 32768 < uint32(ak) {
		goto t
	}
	al = base.I32_clz(x + -1)
	if al == 0 {
		goto c
	}
	if aj != base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(32-al)&65535)%64)) {
		goto c
	}
u:
	l = int32(int64(f) + int64(c))
e:
	*(*int64)(unsafe.Add(a, uint32(l+-8))) = J&31 | base.I64_extend_i32_u(l1)<<5
	aI = l
	goto d
o:
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	return aR
m:
	V = 32 - U
	W = V&65535 + -3
	if uint32(W) < 13 {
		goto v
	}
	X = 32 - base.I32_clz(int32(uint32(p+65539)>>16)+-1)
	Y = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(X)&65535) % 64))
	Z = X & 65535 << 2
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[118])))
	if q == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y<<16+q+-4)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[118]))) = aO
	b = q
	goto a
i:
	o = -1
	goto j
k:
	p = o
	goto l
v:
	r = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(V)&65535) % 64))
	e = W << 2
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	if s == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+s+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))) = aP
	b = s
	goto a
w:
	aa = base.MemoryGrow(m, Y)
	a = m.M
	if aa == -1 {
		goto y
	}
	ab = aa << 16
z:
	b = ab
	goto a
y:
	ab = 0
	goto z
x:
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	if t&65535 != 0 {
		goto A
	}
	ac = 0
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	if u == ac {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, _consts[118])) = aQ
	v = u
C:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = v + r
	b = v
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = t + r
	b = t
	goto a
B:
	ad = 1
	ae = base.MemoryGrow(m, ad)
	a = m.M
	if uint32(ae+ad) < 2 {
		af = ac
		goto n
	}
	v = ae << 16
	goto C
p:
	w = -1
	goto q
r:
	x = w
	goto s
c:
	ap = i + 4
	if uint32(ap) < uint32(i) {
		goto D
	}
	z = ap
E:
	aq = int32(1) << (uint(ag) % 32)
	if uint32(aq) < uint32(z) {
		goto F
	}
	A = aq
G:
	ar = base.I32_clz(A + -1)
	if ar != 0 {
		goto H
	}
	aC = 0
I:
	d = aC
b:
	if d == 0 {
		goto J
	}
	H = int32(int64(d) + int64(c))
	if uint32(l1) < uint32(y) {
		goto K
	}
	I = y
L:
	if I == 0 {
		goto M
	}
	k = 0
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	*(*uint8)(unsafe.Add(a, uint32(H+k))) = uint8(aV)
	aD = k + 1
	if uint32(aD) < uint32(I) {
		k = aD
		goto N
	}
M:
	if 32768 < uint32(ak) {
		goto O
	}
	aE = ai << 2
	aW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(f+aj+-4))) = aW
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[120]))) = f
	l = H
	goto e
t:
	aK = 1
	am = 32
	an = 16
	ao = -1
	aL = 65535
	if base.I32_wrap_i64(aK<<(uint(base.I64_extend_i32_u(am-base.I32_clz(int32(uint32(j+65543)>>(uint(an)%32))+ao))&aL)%64)) == base.I32_wrap_i64(aK<<(uint(base.I64_extend_i32_u(am-base.I32_clz(int32(uint32(x+65539)>>(uint(an)%32))+ao))&aL)%64)) {
		goto u
	}
	goto c
J:
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = 48
	return aY
H:
	as = 32 - ar
	at = as&65535 + -3
	if uint32(at) < 13 {
		goto P
	}
	au = 32 - base.I32_clz(int32(uint32(A+65539)>>16)+-1)
	av = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(au)&65535) % 64))
	aw = au & 65535 << 2
	B = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[118])))
	if B == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(av<<16+B+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[118]))) = aS
	d = B
	goto b
D:
	z = -1
	goto E
F:
	A = z
	goto G
P:
	C = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(as)&65535) % 64))
	g = at << 2
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	if D == 0 {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+D+-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116]))) = aT
	d = D
	goto b
Q:
	ax = base.MemoryGrow(m, av)
	a = m.M
	if ax == -1 {
		goto S
	}
	ay = ax << 16
T:
	d = ay
	goto b
S:
	ay = 0
	goto T
R:
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	if E&65535 != 0 {
		goto U
	}
	az = 0
	F = *(*int32)(unsafe.Add(a, _consts[118]))
	if F == az {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, _consts[118])) = aU
	G = F
W:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))) = G + C
	d = G
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))) = E + C
	d = E
	goto b
V:
	aA = 1
	aB = base.MemoryGrow(m, aA)
	a = m.M
	if uint32(aB+aA) < 2 {
		aC = az
		goto I
	}
	G = aB << 16
	goto W
K:
	I = l1
	goto L
O:
	aF = 16
	aG = 32 - base.I32_clz(int32(uint32(j+65543)>>(uint(aF)%32))+-1)
	aH = aG & 65535 << 2
	aX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))<<(uint(aF)%32)+-4))) = aX
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[118]))) = f
	l = H
	goto e
}
func Fn8952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, Y, Z, aa, ab, w, ac, ad, ae, l, x, af, ag, y, ah, ai int64
	var aj, z, A, n, B, ak, al, am, C, o, an, ao, ap, aq, ar, as int64
	var at, D, au, av, E, aw, ax, ay, F, az, aA, aB, j, G, H, I int64
	var aC, J, aD, aE, aF int64
	var aG, b, aH, p, K, L, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, N, O, k, P, aV, aW, aX int32
	var aY, aZ, a0, f, q, Q, R, e, a1, a2, g, r, S, T, h, c float64
	var s, t, U, u, v, V, a3, a4, a5, a6, W, X, d, a7 float64
	i = 0
	aG = m.G0
	b = aG - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH != 14 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = base.I32_trunc_sat_f64_u(aY)
	L = *(*int32)(unsafe.Add(a, uint32(p+K)))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI != 1 {
		goto j
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = aZ
k:
	q = float64(0)
	if base.F64_gt(f, q)|base.F64_lt(f, q) != 1 {
		e = q
		goto c
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto l
	}
	e = f
c:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK != 0 {
		goto m
	}
	h = base.F64_convert_i32_s(L)
b:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = h
	c = base.F64_convert_i32_s(L)
	if base.F64_lt(e, float64(0)) == 0 {
		t = e
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	s = base.F64_add(e, c)
	*(*float64)(unsafe.Add(a, uint32(l2))) = s
	if base.F64_lt(s, float64(0)) == 0 {
		t = s
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	t = float64(0)
d:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	aN = Fn10148(m, b+272, b+256)
	a = m.M
	if aN != 1 {
		U = t
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	U = c
n:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	aO = Fn10148(m, b+240, b+224)
	a = m.M
	if aO != -1 {
		v = h
		n = l
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn10147(m, b+448, b+208, b+192)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+448))
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l3))) = u
	if base.F64_lt(u, float64(0)) == 0 {
		v = u
		n = z
		goto e
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	v = float64(0)
	n = A
e:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aP = Fn10148(m, b+176, b+160)
	a = m.M
	if aP != 1 {
		V = v
		o = n
		goto o
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l3))) = c
	V = c
	o = C
o:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	aQ = Fn10148(m, b+144, b+128)
	a = m.M
	if aQ != 1 {
		d = float64(0)
		goto f
	}
	if base.I32_wrap_i64(o) != 4 {
		goto p
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	if base.I32_wrap_i64(D) == 4 {
		goto q
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Fn9067(m, b+432, b+96)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
q:
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if E == 4 {
		F = E
		goto r
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	Fn9067(m, b+448, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	F = ay
r:
	if base.I32_wrap_i64(F) != 4 {
		goto g
	}
	az = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if az != 4 {
		goto g
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	Fn9010(m, b+416, 1, a3, a4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = a5
f:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	k = base.I32_trunc_sat_f64_s(d)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(k)
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	G = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	P = Fn8868(m, b+64, b+48, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 14
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(K + 8)
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn10147(m, b+448, b+16, b)
	a = m.M
	if k == 0 {
		goto t
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	base.MemoryCopy(m, p+P+8, p+base.I32_trunc_sat_f64_u(a7), k)
t:
	m.G0 = b + 464
	return
g:
	Fn10017(m, 42, 6552)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 61568)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	Fn9062(m, b+448, b+304)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		a0 = *(*float64)(unsafe.Add(a, uint32(b)+448))
		f = a0
		goto k
	}
a:
	return
l:
	Q = float64(0)
	R = base.F64_trunc(f)
	if base.F64_eq(R, Q) != 0 {
		e = Q
		goto c
	}
	e = R
	goto c
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL != 1 {
		goto u
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = a1
v:
	r = float64(0)
	if base.F64_gt(g, r)|base.F64_lt(g, r) != 1 {
		h = r
		goto b
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	h = g
	goto b
u:
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn9062(m, b+448, b+288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = a2
	goto v
w:
	S = float64(0)
	T = base.F64_trunc(g)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto b
	}
	h = T
	goto b
p:
	if o == 1 {
		W = V
		goto x
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	Fn9067(m, b+448, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	W = a6
x:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	X = base.F64_sub(W, U)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = X
	d = X
	goto f
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto y
	}
	N = 2147483647
z:
	if base.F64_ne(d, d) != 0 {
		goto A
	}
	O = N
B:
	k = O
	goto s
y:
	N = -2147483648
	goto z
A:
	O = 0
	goto B
}
