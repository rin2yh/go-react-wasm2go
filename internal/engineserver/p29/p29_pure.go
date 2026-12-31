package p29

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p28"
	"math"
	"unsafe"
)

func Fn60(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, x, aa, y, z, p, h, ab, ac, ad, ae, i int32
	var af, ag, j, A, B, C, q, c, ah, ai, aj, ak, D, al, am, d int32
	var an, f, r, E, s, ao, ap, aq, t, u, v, ar, as, F, G, at int32
	var au, av, aw, H, ax, ay, az, aA, I, J, w, k, aB, aC, aD, aE int32
	var g, aF, K, l, L, aG, aH, aI int32
	var e, aJ, n, N, O, aK, P, aL, aM, aN, aO, aP, Q, aQ, aR, R int64
	var aS, S, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, T, a3, a4, a5 int64
	var U, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, o, V, bh float64
	W = m.G0
	b = W - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(X-(b+272)) < 131073 {
		goto b
	}
	Fn390(m, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	Fn50(m, b+2320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	x = b + 256
	aa = 6
	y = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[1]))))
	p = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	if uint32(ab) <= uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2]))) = h + z
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(h)>>4)))) = uint8(ad)
	i = h
e:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(i)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	j = ag + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	A = i + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto f
	}
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = q + base.I32_trunc_sat_f64_u(be)
	ah = 1793
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aJ)
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ai)
	aj = 1794
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(aj)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = n
	ak = 6
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ak)
	D = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	if D != 0 {
		goto h
	}
	al = 0
	am = m.G0
	d = am - 32
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	f = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	r = Fn1828(m, f, f)
	a = m.M
	E = f << 3
	if E == al {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+ao, s+96904, E)
i:
	if f < 1 {
		goto j
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	t = 96904
	u = ap
	v = aq
k:
	N = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if N&-8796093022208 != -1618481116086272 {
		F = v
		goto l
	}
	ar = Fn1837(m, base.I32_wrap_i64(N))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ar)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	Fn1834(m, r, u, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	F = as
l:
	G = u + 1
	if f != G {
		t = t + 8
		u = G
		v = F
		goto k
	}
j:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(r)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn721(m, b+2320, b+192, 1058952, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
m:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if Q != 7 {
		goto c
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto c
	}
	o = float64(0)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	V = float64(0)
	if base.F64_gt(o, V)|base.F64_lt(o, V) != 1 {
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	Fn1867(m, b+240, b+112, 83048, 1059024)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ay != 1 {
		goto p
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a0
q:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_add(bh, float64(1))
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn529(m, b+2320, b+80, 83048, b+64, 1059096, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[1]))))
	w = I * 12
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	if uint32(aB) <= uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2]))) = k + J
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = 72
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
	g = k
s:
	aF = 0
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	l = K + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	L = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, K+L, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(q+g))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(g)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn529(m, b+2320, b+48, 83144, b+32, 1059168, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if Q == 0 {
		goto t
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn529(m, b+2320, b+16, 4208, b, 1192800, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
o:
	m.G0 = b + 2336
	return
a:
	return
d:
	ae = Fn1760(m, z, 7)
	a = m.M
	i = ae
	goto e
f:
	C = A
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	goto m
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn1867(m, b+2320, b+160, 83048, 1192728)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = S
	if R != S {
		goto u
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+256))
	H = base.F64_gt(bg, float64(0))
v:
	o = base.F64_convert_i32_u(H)
	goto n
u:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	av = Fn1862(m, b+144, b+128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = base.B2i32(av == -1)
	goto v
t:
	Fn1758(m, 42, 67216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	Fn477(m, b+2320, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto q
r:
	aE = Fn1760(m, J, 72)
	a = m.M
	g = aE
	goto s
}
func Fn87(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, x, R, d, S, T, U, y, V, e, f, g, W int32
	var h, i, j, X, k, l, n, Y, o, p, q, Z, r, s, t, aa int32
	var u, v, w, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj float64
	var z, A, ak, al, am, an, B, C, ao, ap, aq, ar, D, E, as, at int64
	var au, av, F, G, aw, ax, ay, az, H, I, aA, aB, aC, aD, J, K int64
	var aE, aF, aG, aH, c, L, N, aI, aJ int64
	O = m.G0
	b = O - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(P-(b+448)) < 131073 {
		goto c
	}
	Fn390(m, b+448)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x|128 != 195 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = R + base.I32_trunc_sat_f64_u(ad)
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S != 1 {
		goto d
	}
	if x != 195 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = T
l:
	switch y&65535 + -10 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	case 24:
		goto o
	case 29:
		goto p
	case 34:
		goto q
	case 49:
		goto r
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	L = 4680459920988962816
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn471(m, b+336, b+64, b+48, b+32, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn1756(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 2496
	return
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680457721965707264
	goto a
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	y = U
	goto l
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto t
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	K = 4680250464023871488
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	u = b + 256
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto e
	}
	if v&2147483519 == 67 {
		goto e
	}
	aj = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0) != 0 {
		w = u
		goto u
	}
e:
	w = b + 240
u:
	aG = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto v
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = 4680249914268057600
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	r = b + 224
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto f
	}
	if s&2147483519 == 67 {
		goto f
	}
	ai = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0) != 0 {
		t = r
		goto w
	}
f:
	t = b + 208
w:
	aC = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto a
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto x
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = 4680459371233148928
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	o = b + 192
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		q = o
		goto y
	}
g:
	q = b + 176
y:
	ay = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto a
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto z
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = 4680458821477335040
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	k = b + 160
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto h
	}
	if l&2147483519 == 67 {
		goto h
	}
	ag = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0) != 0 {
		n = k
		goto A
	}
h:
	n = b + 144
A:
	au = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto B
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	C = 4680458271721521152
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	h = b + 128
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto i
	}
	if i&2147483519 == 67 {
		goto i
	}
	af = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		j = h
		goto C
	}
i:
	j = b + 112
C:
	aq = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto a
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto s
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = 4680457721965707264
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	e = b + 96
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto j
	}
	if f&2147483519 == 67 {
		goto j
	}
	ae = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0) != 0 {
		g = e
		goto D
	}
j:
	g = b + 80
D:
	am = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680458271721521152
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680458821477335040
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680459371233148928
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680249914268057600
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680250464023871488
	goto a
}
func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, B, c, d, at, k, s, au, C, D, E, F, av int32
	var G, aw, H, I, ax, ay, az, J, e, aA, l, t, aB, K, L, N int32
	var O, aC, P, aD, Q, R, aE, aF, aG, n, u, S, f, aH, o, v int32
	var aI, T, U, V, W, aJ, X, aK, Y, Z, aL, aM, aN, w, aO, aP int32
	var aQ, p, aa, g, aR, q, x, aS, ab, ac, ad, ae, aT, af, aU, ag int32
	var ah, aV, aW, aX, aY, aZ int32
	var y, a0, ai, a1, a2, a3, a4, a5, a6, a7, aj, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, h, bl, bm, z, bn, i, bo, bp int64
	var bq, br, bs, bt, bu, bv, ak int64
	var bw, bx, by, bz, al, bA, am, j, an, ao, ap, A, bB, r float64
	aq = m.G0
	b = aq - 2240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ar-(b+144)) < 131073 {
		goto h
	}
	Fn390(m, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(y) == 0 {
		goto n
	}
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a0 == 7 {
		goto o
	}
	d = B
p:
	if d == 0 {
		k = B
		goto q
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = at
q:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[10])))
	if int32(uint32(s)>>16) != k {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	C = c + au
	D = s & 65535
	E = 3
	F = D << (uint(E) % 32)
	bx = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(C+F+s&65528)+8)) = bx
	*(*uint8)(unsafe.Add(a, uint32(C+D+F&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(E) {
		goto b
	}
	av = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if G == av {
		goto b
	}
	if uint32(d) < uint32(G) {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	H = int32(uint32(d) >> 5)
	I = aw + H&134217472 + H&224
	a1 = *(*int64)(unsafe.Add(a, uint32(I)))
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if a1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(a2^-1) == 0 {
		goto b
	}
r:
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(d)>>9)))) = uint8(ay)
b:
	J = 0
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a7 == 7 {
		goto s
	}
	e = J
t:
	if e == 0 {
		l = J
		goto u
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = aA
u:
	if l == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[14])))
	if int32(uint32(t)>>16) != l {
		goto j
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	K = c + aB
	L = t & 65535
	N = 3
	O = L << (uint(N) % 32)
	bz = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(K+O+t&65528)+8)) = bz
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < uint32(N) {
		goto c
	}
	aC = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	if P == aC {
		goto c
	}
	if uint32(e) < uint32(P) {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = int32(uint32(e) >> 5)
	R = aD + Q&134217472 + Q&224
	a8 = *(*int64)(unsafe.Add(a, uint32(R)))
	a9 = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if a8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(a9^-1) == 0 {
		goto c
	}
v:
	aE = *(*int32)(unsafe.Add(a, _consts[13]))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(e)>>9)))) = uint8(aF)
c:
	n = c + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	al = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(u) & 255
	S = 0
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if be == 7 {
		goto w
	}
	f = S
x:
	if f == 0 {
		o = S
		goto y
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = aH
y:
	if o == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[15])))
	if int32(uint32(v)>>16) != o {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	T = c + aI
	U = v & 65535
	V = 3
	W = U << (uint(V) % 32)
	*(*float64)(unsafe.Add(a, uint32(T+W+v&65528)+8)) = al
	*(*uint8)(unsafe.Add(a, uint32(T+U+W&524224))) = uint8(u)
	if uint32(u&255) < uint32(V) {
		goto d
	}
	aJ = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	if X == aJ {
		goto d
	}
	if uint32(f) < uint32(X) {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = int32(uint32(f) >> 5)
	Z = aK + Y&134217472 + Y&224
	bf = *(*int64)(unsafe.Add(a, uint32(Z)))
	bg = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(bg^-1) == 0 {
		goto d
	}
z:
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(f)>>9)))) = uint8(aM)
d:
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = j
	if 1 < uint64(h+-1) {
		goto A
	}
	an = float64(0)
	if base.F64_gt(j, an)|base.F64_lt(j, an) != 1 {
		goto f
	}
	i = h
	r = j
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = am
	aa = 0
	if y == 7 {
		goto B
	}
	g = aa
C:
	if g == 0 {
		q = aa
		goto D
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	q = aR
D:
	if q == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[16])))
	if int32(uint32(x)>>16) != q {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ab = c + aS
	ac = x & 65535
	ad = 3
	ae = ac << (uint(ad) % 32)
	*(*float64)(unsafe.Add(a, uint32(ab+ae+x&65528)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ae&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(ad) {
		goto e
	}
	aT = 0
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	if af == aT {
		goto e
	}
	if uint32(g) < uint32(af) {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = int32(uint32(g) >> 5)
	ah = aU + ag&134217472 + ag&224
	bo = *(*int64)(unsafe.Add(a, uint32(ah)))
	bp = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bp^-1) == 0 {
		goto e
	}
E:
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(g)>>9)))) = uint8(aW)
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto F
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
G:
	m.G0 = b + 2240
	return
a:
	return
n:
	Fn1758(m, 42, 67216)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d = base.I32_trunc_sat_f64_u(bw)
	goto p
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	Fn529(m, b+2224, b+128, 67200, b+112, 1063200, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	e = base.I32_trunc_sat_f64_u(by)
	goto t
j:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	Fn529(m, b+2224, b+96, 67256, b+80, 1063272, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
w:
	f = base.I32_trunc_sat_f64_u(bA)
	goto x
k:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	Fn529(m, b+2224, b+64, 67272, b+48, 1063344, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
f:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	bB = *(*float64)(unsafe.Add(a, uint32(n)+40))
	i = bn
	r = bB
	goto l
A:
	if h == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	w = b + 32
	z = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if z != 1 {
		goto H
	}
	ao = *(*float64)(unsafe.Add(a, uint32(w)))
	ap = float64(0)
	p = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
g:
	if p != 0 {
		i = h
		r = j
		goto l
	}
	goto f
H:
	A = *(*float64)(unsafe.Add(a, uint32(w)))
	if z&-129 == 67 {
		aO = 0
		aP = *(*int32)(unsafe.Add(a, _consts[5]))
		aQ = *(*int32)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(A))))
		p = base.B2i32(aQ != aO)
		goto g
	}
	if z == 4 {
		p = base.F64_ne(A, float64(0))
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto g
B:
	g = base.I32_trunc_sat_f64_u(am)
	goto C
m:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn529(m, b+2224, b+16, 67280, b, 1063416, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
F:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto G
}
func Fn117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, z, d, e, A, B, g, C, D, E, f, F int32
	var G, H, I, J, K, L, h, i, j int32
	var c, N, n, O, P, Q, R, S, T, o, U, V, k, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL int64
	var p, aM, aN, q, r, s, t, u, l, aO float64
	v = m.G0
	b = v - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(w-(b+480)) < 131073 {
		goto c
	}
	Fn390(m, b+480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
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
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	d = z + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(e)
	if e == y {
		goto d
	}
	if e != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto d
	}
h:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	aM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(d)+40))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = aN
	if n != 1 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
j:
	q = *(*float64)(unsafe.Add(a, uint32(b)+352))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_add(q, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = q
	if e != 6 {
		goto k
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	Fn993(m, b+336, b+208)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(o+-1) {
		goto l
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+336))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
f:
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn1166(m, b+400, b+80, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
n:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto o
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto g
	}
	if i&2147483519 == 67 {
		goto g
	}
	aO = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aO) != 0) != 0 {
		j = h
		goto p
	}
g:
	j = b
p:
	aI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
q:
	m.G0 = b + 2544
	return
a:
	return
d:
	Fn1758(m, 42, 68032)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	Fn477(m, b+352, b+320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	Fn1867(m, b+368, b+304, 66696, 1254864)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn1696(m, b+416, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn1867(m, b+384, b+176, 66696, 1067880)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn1696(m, b+400, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
l:
	if o == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	g = b + 192
	k = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if k != 1 {
		goto r
	}
	t = *(*float64)(unsafe.Add(a, uint32(g)))
	u = float64(0)
	f = base.F64_gt(t, u) | base.F64_lt(t, u)
b:
	if f == 0 {
		goto f
	}
	goto e
r:
	l = *(*float64)(unsafe.Add(a, uint32(g)))
	if k&-129 == 67 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[5]))
		E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(l))))
		f = base.B2i32(E != C)
		goto b
	}
	if k == 4 {
		f = base.F64_ne(l, float64(0))
		goto b
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) != 0)
	goto b
o:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto q
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, B, c, d, at, k, s, au, C, D, E, F, av int32
	var G, aw, H, I, ax, ay, az, J, e, aA, l, t, aB, K, L, N int32
	var O, aC, P, aD, Q, R, aE, aF, aG, n, u, S, f, aH, o, v int32
	var aI, T, U, V, W, aJ, X, aK, Y, Z, aL, aM, aN, w, aO, aP int32
	var aQ, p, aa, g, aR, q, x, aS, ab, ac, ad, ae, aT, af, aU, ag int32
	var ah, aV, aW, aX, aY, aZ int32
	var y, a0, ai, a1, a2, a3, a4, a5, a6, a7, aj, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, h, bl, bm, z, bn, i, bo, bp int64
	var bq, br, bs, bt, bu, bv, ak int64
	var bw, bx, by, bz, al, bA, am, j, an, ao, ap, A, bB, r float64
	aq = m.G0
	b = aq - 2240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ar-(b+144)) < 131073 {
		goto h
	}
	Fn390(m, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(y) == 0 {
		goto n
	}
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a0 == 7 {
		goto o
	}
	d = B
p:
	if d == 0 {
		k = B
		goto q
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = at
q:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[17])))
	if int32(uint32(s)>>16) != k {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	C = c + au
	D = s & 65535
	E = 3
	F = D << (uint(E) % 32)
	bx = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(C+F+s&65528)+8)) = bx
	*(*uint8)(unsafe.Add(a, uint32(C+D+F&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(E) {
		goto b
	}
	av = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if G == av {
		goto b
	}
	if uint32(d) < uint32(G) {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	H = int32(uint32(d) >> 5)
	I = aw + H&134217472 + H&224
	a1 = *(*int64)(unsafe.Add(a, uint32(I)))
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if a1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(a2^-1) == 0 {
		goto b
	}
r:
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(d)>>9)))) = uint8(ay)
b:
	J = 0
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a7 == 7 {
		goto s
	}
	e = J
t:
	if e == 0 {
		l = J
		goto u
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = aA
u:
	if l == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[18])))
	if int32(uint32(t)>>16) != l {
		goto j
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	K = c + aB
	L = t & 65535
	N = 3
	O = L << (uint(N) % 32)
	bz = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(K+O+t&65528)+8)) = bz
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < uint32(N) {
		goto c
	}
	aC = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	if P == aC {
		goto c
	}
	if uint32(e) < uint32(P) {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = int32(uint32(e) >> 5)
	R = aD + Q&134217472 + Q&224
	a8 = *(*int64)(unsafe.Add(a, uint32(R)))
	a9 = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if a8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(a9^-1) == 0 {
		goto c
	}
v:
	aE = *(*int32)(unsafe.Add(a, _consts[13]))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(e)>>9)))) = uint8(aF)
c:
	n = c + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	al = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(u) & 255
	S = 0
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if be == 7 {
		goto w
	}
	f = S
x:
	if f == 0 {
		o = S
		goto y
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = aH
y:
	if o == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[19])))
	if int32(uint32(v)>>16) != o {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	T = c + aI
	U = v & 65535
	V = 3
	W = U << (uint(V) % 32)
	*(*float64)(unsafe.Add(a, uint32(T+W+v&65528)+8)) = al
	*(*uint8)(unsafe.Add(a, uint32(T+U+W&524224))) = uint8(u)
	if uint32(u&255) < uint32(V) {
		goto d
	}
	aJ = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	if X == aJ {
		goto d
	}
	if uint32(f) < uint32(X) {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = int32(uint32(f) >> 5)
	Z = aK + Y&134217472 + Y&224
	bf = *(*int64)(unsafe.Add(a, uint32(Z)))
	bg = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(bg^-1) == 0 {
		goto d
	}
z:
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(f)>>9)))) = uint8(aM)
d:
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = j
	if 1 < uint64(h+-1) {
		goto A
	}
	an = float64(0)
	if base.F64_gt(j, an)|base.F64_lt(j, an) != 1 {
		goto f
	}
	i = h
	r = j
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = am
	aa = 0
	if y == 7 {
		goto B
	}
	g = aa
C:
	if g == 0 {
		q = aa
		goto D
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	q = aR
D:
	if q == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[20])))
	if int32(uint32(x)>>16) != q {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ab = c + aS
	ac = x & 65535
	ad = 3
	ae = ac << (uint(ad) % 32)
	*(*float64)(unsafe.Add(a, uint32(ab+ae+x&65528)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ae&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(ad) {
		goto e
	}
	aT = 0
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	if af == aT {
		goto e
	}
	if uint32(g) < uint32(af) {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = int32(uint32(g) >> 5)
	ah = aU + ag&134217472 + ag&224
	bo = *(*int64)(unsafe.Add(a, uint32(ah)))
	bp = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bp^-1) == 0 {
		goto e
	}
E:
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(g)>>9)))) = uint8(aW)
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto F
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
G:
	m.G0 = b + 2240
	return
a:
	return
n:
	Fn1758(m, 42, 67216)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d = base.I32_trunc_sat_f64_u(bw)
	goto p
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	Fn529(m, b+2224, b+128, 67200, b+112, 1063992, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	e = base.I32_trunc_sat_f64_u(by)
	goto t
j:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	Fn529(m, b+2224, b+96, 67256, b+80, 1064064, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
w:
	f = base.I32_trunc_sat_f64_u(bA)
	goto x
k:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	Fn529(m, b+2224, b+64, 67272, b+48, 1064136, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
f:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	bB = *(*float64)(unsafe.Add(a, uint32(n)+40))
	i = bn
	r = bB
	goto l
A:
	if h == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	w = b + 32
	z = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if z != 1 {
		goto H
	}
	ao = *(*float64)(unsafe.Add(a, uint32(w)))
	ap = float64(0)
	p = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
g:
	if p != 0 {
		i = h
		r = j
		goto l
	}
	goto f
H:
	A = *(*float64)(unsafe.Add(a, uint32(w)))
	if z&-129 == 67 {
		aO = 0
		aP = *(*int32)(unsafe.Add(a, _consts[5]))
		aQ = *(*int32)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(A))))
		p = base.B2i32(aQ != aO)
		goto g
	}
	if z == 4 {
		p = base.F64_ne(A, float64(0))
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto g
B:
	g = base.I32_trunc_sat_f64_u(am)
	goto C
m:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn529(m, b+2224, b+16, 67280, b, 1064208, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
F:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto G
}
func Fn185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, w, x, y, al, am, an, z, A, B, C int32
	var ao, ap, aq, ar, as, D, E, F, at, au, av, aw, ax, G, H, n int32
	var j, ay, az, aA, aB, k, aC, aD, l, I, J, K, L, c, aE, aF int32
	var N, aG, aH, d, aI, i, o, O, p, aJ, aK, aL, q, r, s, aM int32
	var aN, P, Q, aO, aP int32
	var e, aQ, aR, aS, aT, aU, R, S, aV, aW, aX, aY, aZ, T, a0, a1 int64
	var a2, a3, a4, U, a5, a6, a7, V, W, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, X, Y, bj, Z, bk, bl, bm int64
	var f, aa, t, ab, g, ac, u, ad, bn, h, ae, v, af, bo, bp, bq float64
	ag = m.G0
	b = ag - 4480
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ah-(b+352)) < 131073 {
		goto b
	}
	Fn390(m, b+352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	Fn1867(m, b+336, b+224, 94648, 1202376)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if aS == 1 {
		w = b + 336
		goto d
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	Fn489(m, b+2432, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = b + 2432
d:
	f = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
f:
	if y&32 == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto h
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	Fn807(m, b+304, b+192, b+176, 2012170045)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if aX == 1 {
		z = b + 304
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn489(m, b+2432, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = b + 2432
i:
	g = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	C = 128
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(B | C)
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn529(m, b+320, b+144, 82800, b+C, 1202448, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
g:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn1867(m, b+2432, b+112, 85144, 1202520)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	bn = *(*float64)(unsafe.Add(a, uint32(b)+336))
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn1867(m, b+2432, b+96, 94840, 1202592)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	Fn1867(m, b+288, b+80, 94648, 1202664)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if ba == 1 {
		D = b + 288
		goto l
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	Fn489(m, b+2432, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	D = b + 2432
l:
	h = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
n:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn1867(m, b+272, b+48, 94864, 1202736)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn184(m, b+2432, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+304))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 33030144 <= uint32(b+2432) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(av-(b+2432)) < 131073 {
		goto c
	}
	Fn390(m, b+2432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	ax = 4
	G = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[1]))))
	n = G * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(ay) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = j + H
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(j)>>4)))) = uint8(aA)
	k = j
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	l = aD + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ax)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	I = k + 16
	J = 2147483647
	if uint32(I) < uint32(J) {
		goto q
	}
	K = J
r:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	bq = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = L + base.I32_trunc_sat_f64_u(bq)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bp
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bn
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_s(F | 12)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bo
	aF = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aF)
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	if N != 0 {
		goto s
	}
	aG = 0
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	o = Fn1828(m, i, i)
	a = m.M
	O = i << 3
	if O == aG {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = *(*int32)(unsafe.Add(a, uint32(p+o)+4))
	base.MemoryCopy(m, p+aJ, p+94904, O)
t:
	if i < 1 {
		goto u
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	q = 94904
	r = aK
	s = aL
v:
	X = *(*int64)(unsafe.Add(a, uint32(s+q)))
	if X&-8796093022208 != -1618481116086272 {
		P = s
		goto w
	}
	aM = Fn1837(m, base.I32_wrap_i64(X))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aM)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bj
	Fn1834(m, o, r, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	P = aN
w:
	Q = r + 1
	if i != Q {
		q = q + 8
		r = Q
		s = P
		goto v
	}
u:
	m.G0 = d + 32
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(o)
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn721(m, b+2400, b+16, 1058232, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
x:
	m.G0 = b + 4480
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		x = 0
		goto y
	}
	aa = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aa)), f)
	if base.F64_lt(t, float64(0)) != 0 {
		goto z
	}
	ab = t
A:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
y:
	y = x
	goto f
z:
	ab = base.F64_add(t, aa)
	goto A
h:
	Fn1758(m, 42, 67216)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto B
	}
	ac = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ac)), g)
	if base.F64_lt(u, float64(0)) != 0 {
		goto C
	}
	ad = u
D:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
B:
	B = A
	goto k
C:
	ad = base.F64_add(u, ac)
	goto D
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		E = 0
		goto E
	}
	ae = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ae)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto F
	}
	af = v
G:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
E:
	F = E
	goto n
F:
	af = base.F64_add(v, ae)
	goto G
o:
	aB = Fn1760(m, H, 7)
	a = m.M
	k = aB
	goto p
q:
	K = I
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(N)
	goto x
}
func Fn194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aq, b, ar, as, at, x, au, y, av, z, A, p, f, aw, ax, ay int32
	var az, g, aA, aB, h, B, C, D, aC, c, aD, E, aE, F, G, aF int32
	var aG, aH, H, aI, I, J, aJ, aK, aL, K, aM, L, N, aN, aO, aP int32
	var O, aQ, P, Q, aR, aS, i, aT, R, aU, S, T, aV, aW, aX, q int32
	var r, aY, aZ, a0, j, k, a1, a2, a3, U, a4, V, W, a5, a6, d int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, X, bp, Y, Z, bq, br, bs, bt, bu int32
	var aa, bv, bw, ab, ac, ad, ae, bx, by, af, bz, bA, bB, bC, ag, bD int64
	var bE, ah, bF, bG, s, bH, bI, l, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, t, n, ai, aj, ak, bT, bU, u, bV, bW, bX, bY, o, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, e, ca, cb, cc, cd, v, al, am, an, w, ao, ap float64
	aq = m.G0
	b = aq - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ar-(b+320)) < 131073 {
		goto j
	}
	Fn390(m, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	Fn1867(m, b+304, b+208, 94528, 1165440)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = base.I32_wrap_i64(ab)
	if x == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn529(m, b+2368, b+192, 94528, b+176, 1165512, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	y = b + 2368
	av = 2
	z = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[1]))))
	p = z * 12
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	if uint32(aw) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2]))) = f + A
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(f)>>4)))) = uint8(ay)
	g = f
o:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(g)
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	h = aB + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aA)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	B = g + 16
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto p
	}
	D = C
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	c = aC + l1
	af = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(c)+1184)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+1176)) = ca
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto b
	}
	aD = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	if E == aD {
		goto b
	}
	if uint32(l1) < uint32(E) {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	F = int32(uint32(l1) >> 5)
	G = aE + F&134217472 + F&224
	bz = *(*int64)(unsafe.Add(a, uint32(G)))
	bA = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bA^-1) == 0 {
		goto b
	}
r:
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(l1)>>9)))) = uint8(aG)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+1312)) = uint8(ab)
	cb = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+1304)) = cb
	if uint32(x) < 3 {
		goto c
	}
	aH = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	if H == aH {
		goto c
	}
	if uint32(l1) < uint32(H) {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	I = int32(uint32(l1) >> 5)
	J = aI + I&134217472 + I&224
	bB = *(*int64)(unsafe.Add(a, uint32(J)))
	bC = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if bB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bC^-1) == 0 {
		goto c
	}
s:
	aJ = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(l1)>>9)))) = uint8(aK)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+1288)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1296)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto d
	}
	aL = 0
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	if K == aL {
		goto d
	}
	if uint32(l1) < uint32(K) {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	L = int32(uint32(l1) >> 5)
	N = aM + L&134217472 + L&224
	bD = *(*int64)(unsafe.Add(a, uint32(N)))
	bE = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if bD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bE^-1) == 0 {
		goto d
	}
t:
	aN = *(*int32)(unsafe.Add(a, _consts[13]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l1)>>9)))) = uint8(aO)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	cd = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+1272)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1280)) = uint8(ah)
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto e
	}
	aP = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	if O == aP {
		goto e
	}
	if uint32(l1) < uint32(O) {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	P = int32(uint32(l1) >> 5)
	Q = aQ + P&134217472 + P&224
	bF = *(*int64)(unsafe.Add(a, uint32(Q)))
	bG = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if bF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bG^-1) == 0 {
		goto e
	}
u:
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(l1)>>9)))) = uint8(aS)
e:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1440)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+1424)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+1408)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+1520)) = uint8(i)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1512)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+1432)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(c)+1400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+1256)) = b9
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto f
	}
	aT = 0
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	if R == aT {
		goto f
	}
	if uint32(l1) < uint32(R) {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	S = int32(uint32(l1) >> 5)
	T = aU + S&134217472 + S&224
	bH = *(*int64)(unsafe.Add(a, uint32(T)))
	bI = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if bH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bI^-1) == 0 {
		goto f
	}
v:
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(l1)>>9)))) = uint8(aW)
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	Fn1166(m, l2, b+160, b+144, b+128, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
w:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1328)))
	v = *(*float64)(unsafe.Add(a, uint32(c)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto x
	}
	al = float64(0)
	if base.F64_gt(v, al)|base.F64_lt(v, al) == 1 {
		goto k
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
z:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	Fn187(m, b+2368, l1)
	a = m.M
	bu = m.ExcPending
	if bu == 0 {
		b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = b8
		m.G0 = b + 2384
		return
	}
a:
	return
m:
	Fn1758(m, 42, 67216)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	az = Fn1760(m, A, 7)
	a = m.M
	g = az
	goto o
p:
	D = B
	goto q
k:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1520)) = uint8(k)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1512)) = n
	a1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1328)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(c)+1320)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+1440)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+1432)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+1424)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = -4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(c)+1408)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+1400)) = n
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	ao = *(*float64)(unsafe.Add(a, uint32(c)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ao
	if ai != 1 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(c)+1192)) = base.F64_add(ao, float64(1))
g:
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1216)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = 0
	bo = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	if X == bo {
		goto l
	}
	if uint32(l1) < uint32(X) {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = int32(uint32(l1) >> 5)
	Z = bp + Y&134217472 + Y&224
	bX = *(*int64)(unsafe.Add(a, uint32(Z)))
	bY = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bY^-1) == 0 {
		goto l
	}
B:
	bq = *(*int32)(unsafe.Add(a, _consts[13]))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(l1)>>9)))) = uint8(br)
l:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	Fn1166(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b6
	goto w
x:
	if q&255 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
		goto z
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	r = b + 96
	t = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if t != 1 {
		goto C
	}
	am = *(*float64)(unsafe.Add(a, uint32(r)))
	an = float64(0)
	j = base.F64_gt(am, an) | base.F64_lt(am, an)
h:
	if j == 0 {
		goto y
	}
	goto k
C:
	w = *(*float64)(unsafe.Add(a, uint32(r)))
	if t&-129 == 67 {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[5]))
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(w))))
		j = base.B2i32(a0 != aY)
		goto h
	}
	if t == 4 {
		j = base.F64_ne(w, float64(0))
		goto h
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(w) != 0)
	goto h
A:
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	bT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	Fn845(m, b+2368, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(c)+1200)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+1192)) = ap
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto i
	}
	a3 = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	if U == a3 {
		goto i
	}
	if uint32(l1) < uint32(U) {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	V = int32(uint32(l1) >> 5)
	W = a4 + V&134217472 + V&224
	bV = *(*int64)(unsafe.Add(a, uint32(W)))
	bW = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if bV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bW^-1) == 0 {
		goto i
	}
D:
	a5 = *(*int32)(unsafe.Add(a, _consts[13]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(l1)>>9)))) = uint8(a6)
i:
	if u&-129 != 67 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(ap)
	a7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a7 != d {
		goto E
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = a8
E:
	a9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a9 != d {
		goto F
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = ba
F:
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	if bb != d {
		goto G
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bc
G:
	bd = *(*int32)(unsafe.Add(a, _consts[31]))
	if bd != d {
		goto H
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = be
H:
	bf = *(*int32)(unsafe.Add(a, _consts[33]))
	if bf != d {
		goto I
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = bg
I:
	bh = *(*int32)(unsafe.Add(a, _consts[35]))
	if bh != d {
		goto J
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = bi
J:
	bj = *(*int32)(unsafe.Add(a, _consts[37]))
	if bj != d {
		goto K
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = bk
K:
	bl = *(*int32)(unsafe.Add(a, _consts[39]))
	if bl != d {
		goto L
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = bm
L:
	goto g
	goto g
}
func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aG, b, aH, aI, v, aJ, aK, aL, l, O, g, aM, aN, c, P, w int32
	var aO, aP, aQ, Q, R, S, T, x, aR, y, z, aS, aT, j, U, A int32
	var aU, aV, aW, n, B, aX, aY, aZ, o, a0, a1, V, a2, a3, a4, W int32
	var X, Y, C, p, a5, a6, a7, k, h, Z, a8, aa, a9, D, ab, ac int32
	var ba, ad, bb, bc, bd int32
	var q, d, be, bf, E, bg, bh, ae, f, af, ag, bi, bj, bk, bl, bm int64
	var ah, bn, bo, bp, bq, ai, br, F, G, bs, bt, H, bu, bv, r, aj int64
	var ak, bw, bx, by, bz, bA, bB, al, bC, bD, am, an, ao, ap, aq, s int64
	var ar, as, bE, bF, bG, bH, bI, t, at, au, bJ, bK, bL, bM, bN, bO int64
	var av int64
	var i, aw, ax, ay, I, bP, bQ, bR, u, az, aA, aB, J, K, aC, aD float64
	var L, aE, N, aF, bS, e float64
	aG = m.G0
	b = aG - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aH-(b+448)) < 131073 {
		goto i
	}
	Fn390(m, b+448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = i
	if 1 < uint64(d+-1) {
		goto o
	}
	aw = float64(0)
	if base.F64_gt(i, aw)|base.F64_lt(i, aw) == 1 {
		goto j
	}
	u = i
	ai = d
p:
	az = float64(0)
	if base.F64_gt(u, az)|base.F64_lt(u, az) != 1 {
		K = u
		G = ai
		goto k
	}
q:
	if base.I32_wrap_i64(d) != 5 {
		goto r
	}
	aE = float64(0)
s:
	N = aE
t:
	aF = float64(0)
	if base.F64_gt(N, aF)|base.F64_lt(N, aF) != 1 {
		goto b
	}
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0 != 72 {
		goto v
	}
	a1 = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(bS))+12))
	if a2 == a1 {
		goto w
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	Fn1867(m, b+432, b+128, 68168, 1087464)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	aj = 4680366462500601856
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	ak = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	bw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn1696(m, b+2496, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 2512
	return
a:
	return
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = G
	if uint64(G+-1) <= 1 {
		N = K
		goto t
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	B = b + 240
	H = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if H != 1 {
		goto x
	}
	aC = *(*float64)(unsafe.Add(a, uint32(B)))
	aD = float64(0)
	o = base.F64_gt(aC, aD) | base.F64_lt(aC, aD)
e:
	if o == 0 {
		goto b
	}
	goto u
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	br = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	A = b + 288
	F = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if F != 1 {
		goto z
	}
	aA = *(*float64)(unsafe.Add(a, uint32(A)))
	aB = float64(0)
	n = base.F64_gt(aA, aB) | base.F64_lt(aA, aB)
f:
	if n != 0 {
		goto q
	}
	K = i
	G = d
	goto k
j:
	O = base.I32_wrap_i64(d)
	if O != 33 {
		goto A
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	g = b + 400
	aM = 0
	aN = m.G0
	c = aN - 48
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	bP = *(*float64)(unsafe.Add(a, uint32(b+272)))
	w = P + base.I32_trunc_sat_f64_u(bP)
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if aO == aM {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aP != 0 {
		goto C
	}
B:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
c:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag
	bi = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bi
	Q = base.I32_wrap_i64(ag)
	if Q == 33 {
		goto D
	}
	if Q != 6 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
l:
	m.G0 = c + 48
	bl = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	R = b + 256
	S = 7648
	T = 8
	ah = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if ah&-129 == 67 {
		goto F
	}
	j = 0
d:
	U = base.B2i32(j == 0)
G:
	u = base.F64_convert_i32_u(U)
	ai = 2
	goto p
o:
	if d == 0 {
		goto b
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	v = b + 304
	E = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if E != 1 {
		goto H
	}
	ax = *(*float64)(unsafe.Add(a, uint32(v)))
	ay = float64(0)
	l = base.F64_gt(ax, ay) | base.F64_lt(ax, ay)
g:
	if l == 0 {
		goto y
	}
	goto j
H:
	I = *(*float64)(unsafe.Add(a, uint32(v)))
	if E&-129 == 67 {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[5]))
		aL = *(*int32)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(I))))
		l = base.B2i32(aL != aJ)
		goto g
	}
	if E == 4 {
		l = base.F64_ne(I, float64(0))
		goto g
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(I) != 0)
	goto g
A:
	U = base.B2i32(O != 6)
	goto G
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(P+aQ)))
	if f == 0 {
		af = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = af
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = af
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn1739(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto l
D:
	bj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bk
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bQ))
	goto l
F:
	bR = *(*float64)(unsafe.Add(a, uint32(R)))
	x = base.I32_trunc_sat_f64_u(bR)
	if S == x {
		j = 1
		goto d
	}
	aR = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = y + x
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if aS != T {
		goto I
	}
	if ah == 195 {
		goto J
	}
	aT = Fn1848(m, S, x, T)
	a = m.M
	j = aT
	goto d
I:
	j = aR
	goto d
J:
	bn = *(*int64)(unsafe.Add(a, uint32(z+4)))
	bo = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	bp = *(*int64)(unsafe.Add(a, uint32(z+4)))
	bq = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	j = base.B2i32(bn == bo) & base.B2i32(bp == bq)
	goto d
z:
	J = *(*float64)(unsafe.Add(a, uint32(A)))
	if F&-129 == 67 {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[5]))
		aW = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(J))))
		n = base.B2i32(aW != aU)
		goto f
	}
	if F == 4 {
		n = base.F64_ne(J, float64(0))
		goto f
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(J) != 0)
	goto f
x:
	L = *(*float64)(unsafe.Add(a, uint32(B)))
	if H&-129 == 67 {
		aX = 0
		aY = *(*int32)(unsafe.Add(a, _consts[5]))
		aZ = *(*int32)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(L))))
		o = base.B2i32(aZ != aX)
		goto e
	}
	if H == 4 {
		o = base.F64_ne(L, float64(0))
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto e
r:
	aE = float64(1)
	goto s
v:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	Fn1867(m, b+416, b+224, 68168, 1256376)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	at = 4680366462500601856
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	au = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn1696(m, b+2496, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
w:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	X = 72
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[1]))))
	C = W * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	if uint32(a5) <= uint32(p) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2]))) = p + Y
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(p)>>4)))) = uint8(X)
	k = p
L:
	h = V + k
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -536561674281192
	al = 3
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	Z = b + 32
	e = *(*float64)(unsafe.Add(a, uint32(Z)))
	am = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	an = am + -1
	if uint64(al) < uint64(an) {
		goto h
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto M
	}
	ao = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ao) {
		goto N
	}
	ap = ao
O:
	s = ap
m:
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = ba + k
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	if s == 0 {
		goto P
	}
	ar = s
Q:
	*(*int64)(unsafe.Add(a, uint32(ad+8)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = -536561674272760
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(k)
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	Fn804(m, b+2496, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
K:
	a7 = Fn1760(m, Y, X)
	a = m.M
	k = a7
	goto L
h:
	s = am<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
M:
	if base.F64_ge(e, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
R:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	ac = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
S:
	s = base.I64_extend_i32_u(ac) | -2212217395085312
	goto m
N:
	ap = 9221120237041090560
	goto O
n:
	a8 = 0
	aa = Fn1738(m, a8, 4)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	D = aa + a9
	aq = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(e, float64(0))
	if uint64(aq) < 4294967296 {
		goto T
	}
	ab = 2
U:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	ac = aa
	goto S
T:
	ab = 1
	goto U
P:
	ar = -2243003720663040
	goto Q
}
func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, d, p, e, q, f, r, g, s int32
	var c, t, u, h, v, i, w, x, y, z, A int64
	var B, C float64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	Fn835(m, b+160, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if h == 0 {
		goto d
	}
	if h != 7 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(B) != 0 {
		goto c
	}
d:
	Fn1758(m, 42, 68032)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	e = p + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	C = *(*float64)(unsafe.Add(a, uint32(e)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	f = Fn1738(m, d, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	g = f + r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 142
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(f)
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn1171(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 2224
	return
}
func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, g, V, W, X, d, Y, Z, aa int32
	var c, ab, ac, ad, ae, af, ag, j, k, ah, ai, l, aj, n, o, e int64
	var ak, al, p, q, f, am, an, ao, ap, aq, ar, r, as, s, t, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, u, v, aF, aG, aH int64
	var aI, w, aJ, aK, h, aL, aM, aN, aO, x int64
	var aP, aQ, y, z, A, B, i float64
	C = m.G0
	b = C - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(D-(b+560)) < 131073 {
		goto d
	}
	Fn390(m, b+560)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	Fn1867(m, b+528, b+368, 93848, 1220592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	Fn1867(m, b+448, b+352, 93864, 1220664)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	Fn1867(m, b+448, b+336, 82296, 1220736)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	if l != 1 {
		goto f
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto g
	}
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	Fn1159(m, b+448, b+320, b+304, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	Fn1159(m, b+448, b+272, b+256, b+240)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn248(m, b+448, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn1867(m, b+448, b+208, 82280, 1220808)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	if base.I32_wrap_i64(r) != 7 {
		goto h
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto i
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto j
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	t = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn529(m, b+496, b+192, 68192, b+176, 1220880, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn1867(m, b+480, b+160, 82280, 1220952)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn1867(m, b+464, b+144, 98056, 1221024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn1159(m, b+448, b+128, b+112, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2608
	return
a:
	return
k:
	Fn1758(m, 42, 67216)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1758(m, 42, 67216)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto k
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	v = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn529(m, b+496, b+80, 68192, b+64, 1221096, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	Fn1867(m, b+480, b+48, 93744, 1221168)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(w+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+480))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto b
	}
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn529(m, b+464, b+16, 93728, b, 1221240, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
l:
	if w == 0 {
		goto e
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	g = b + 32
	h = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if h != 1 {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(g)))
	B = float64(0)
	d = base.F64_gt(A, B) | base.F64_lt(A, B)
c:
	if d != 0 {
		goto b
	}
	goto e
m:
	i = *(*float64)(unsafe.Add(a, uint32(g)))
	if h&-129 == 67 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[5]))
		X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(i))))
		d = base.B2i32(X != V)
		goto c
	}
	if h == 4 {
		d = base.F64_ne(i, float64(0))
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) != 0)
	goto c
}
func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, j, X, Y, Z, d, aa, ab, ac, ad, w, x int32
	var k, e, ae, af, ag, ah, c, ai, y, f, z, aj, ak, al, am, an int32
	var ao, ap, l, aq, ar, as, g, at, n, au, av, aw, h, ax, ay, az int32
	var aA, aB, aC int32
	var i, aD, aE, A, aF, aG, o, aH, aI, aJ, aK, B, C, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, D, E, aX, aY, aZ, a0, p int64
	var a1, a2, a3, q, a4, a5, r, a6, a7, a8, s, a9, ba, bb, bc, bd int64
	var be, bf, bg, F int64
	var G, H, I, J, t, bh, bi, K, L, N, O, u, P, Q, R, S float64
	var v float64
	T = m.G0
	b = T - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(U-(b+384)) < 131073 {
		goto h
	}
	Fn390(m, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn1867(m, b+368, b+272, 82320, 1100928)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(A+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+368))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto i
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2432
	return
a:
	return
l:
	Fn1758(m, 42, 67216)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn1867(m, b+352, b+240, 82344, 1101000)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if ab != 7 {
		goto b
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(bh) != 0 {
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[1]))))
	k = w * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	if uint32(ae) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2]))) = e + x
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = 72
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(e)>>4)))) = uint8(ag)
	c = e
n:
	ai = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	z = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	base.MemoryFill(m, y+z, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(ad+c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(c)
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn1867(m, b+288, b+224, 82376, 1101072)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn1867(m, b+304, b+208, 82320, 1103376)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	Fn284(m, b+288, l1, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+288))
	am = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	Fn1867(m, b+288, b+144, 80136, 1103448)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn1867(m, b+288, b+128, 82392, 1103520)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	if am != 2 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto d
	}
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn1867(m, b+288, b+112, 82424, 1103592)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	if 1 < uint64(p+-1) {
		goto p
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto j
	}
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto l
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn529(m, b+288, b+48, 82376, b+32, 1103808, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
k:
	if A == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	j = b + 256
	o = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if o != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(j)))
	J = float64(0)
	d = base.F64_gt(I, J) | base.F64_lt(I, J)
e:
	if d == 0 {
		goto b
	}
	goto i
q:
	t = *(*float64)(unsafe.Add(a, uint32(j)))
	if o&-129 == 67 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[5]))
		Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(t))))
		d = base.B2i32(Z != X)
		goto e
	}
	if o == 4 {
		d = base.F64_ne(t, float64(0))
		goto e
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto e
m:
	ah = Fn1760(m, x, 72)
	a = m.M
	c = ah
	goto n
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn529(m, b+288, b+16, 82344, b, 1103736, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn1867(m, b+288, b+80, 83712, 1103664)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	if 1 < uint64(r+-1) {
		goto s
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
	goto d
p:
	if p == 0 {
		goto c
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	l = b + 96
	q = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if q != 1 {
		goto t
	}
	N = *(*float64)(unsafe.Add(a, uint32(l)))
	O = float64(0)
	g = base.F64_gt(N, O) | base.F64_lt(N, O)
f:
	if g == 0 {
		goto c
	}
	goto j
t:
	u = *(*float64)(unsafe.Add(a, uint32(l)))
	if q&-129 == 67 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[5]))
		as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(u))))
		g = base.B2i32(as != aq)
		goto f
	}
	if q == 4 {
		g = base.F64_ne(u, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto f
s:
	if r == 0 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	n = b + 64
	s = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if s != 1 {
		goto u
	}
	R = *(*float64)(unsafe.Add(a, uint32(n)))
	S = float64(0)
	h = base.F64_gt(R, S) | base.F64_lt(R, S)
g:
	if h == 0 {
		goto c
	}
	goto d
u:
	v = *(*float64)(unsafe.Add(a, uint32(n)))
	if s&-129 == 67 {
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[5]))
		aw = *(*int32)(unsafe.Add(a, uint32(av+base.I32_trunc_sat_f64_u(v))))
		h = base.B2i32(aw != au)
		goto g
	}
	if s == 4 {
		h = base.F64_ne(v, float64(0))
		goto g
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto g
r:
	Fn1758(m, 42, 67216)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, N, O, P, k, Q, R, S, l, n, o, i, e int32
	var T, U, V, d, f, p, W, q, X, j, r, s, Y, Z, t, aa int32
	var ab, ac, ad, ae, af, ag, u, ah, ai, aj, v, ak, al, am int32
	var g, an, ao, ap, aq, w, ar, as, at, au, av, aw, ax, x, y, z int64
	var A, B, h, C, D, ay, az, aA, E, F, aB, aC, aD, aE, aF, aG int64
	var aH, aI, G, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, H int64
	var aX, aY, c, aZ, a0, I, a1 float64
	J = m.G0
	b = J - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(K-(b+368)) < 131073 {
		goto c
	}
	Fn390(m, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	Fn1867(m, b+352, b+272, 82264, 1154784)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if O != 72 {
		goto h
	}
	P = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Q = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(aX))+12))
	if Q == P {
		goto i
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	Fn1867(m, b+304, b+192, 68168, 1154856)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aY
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn1159(m, b+304, b+176, b+160, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn1867(m, b+304, b+80, 82264, 1154928)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	if base.I32_wrap_i64(G) != 72 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(aZ))))
	u = 1
	I = base.F64_convert_i32_u(af)
k:
	if u == 0 {
		goto e
	}
	if base.F64_ne(I, float64(1)) != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	Fn1867(m, b+304, b+48, 82280, 1155000)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(b)+312))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	v = 0
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.B2i32(aj != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a1) != v))
	if ah == v {
		goto l
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	Fn529(m, b+304, b+32, 82240, b+16, 1155072, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn30(m, b+304, l1, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2416
	return
a:
	return
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn1867(m, b+320, b+256, 68168, 1274304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	Fn1159(m, b+304, b+240, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
i:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	n = 72
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[1]))))
	i = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if uint32(T) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))) = e + o
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(e)>>4)))) = uint8(n)
	d = e
n:
	f = k + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	p = b + 128
	c = *(*float64)(unsafe.Add(a, uint32(p)))
	x = *(*int64)(unsafe.Add(a, uint32(p)+8))
	y = x + -1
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
	z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	h = A
f:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	t = Z + d
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if h == 0 {
		goto r
	}
	C = h
s:
	*(*int64)(unsafe.Add(a, uint32(t+Y)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(d)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn804(m, b+304, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
m:
	V = Fn1760(m, o, n)
	a = m.M
	d = V
	goto n
b:
	h = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
u:
	h = base.I64_extend_i32_u(s) | -2212217395085312
	goto f
p:
	A = 9221120237041090560
	goto q
g:
	W = 0
	q = Fn1738(m, W, 4)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	j = q + X
	B = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(B) < 4294967296 {
		goto v
	}
	r = 2
w:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	s = q
	goto u
v:
	r = 1
	goto w
r:
	C = -2243003720663040
	goto s
j:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	Fn1167(m, b+304, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	u = base.B2i32(aM == 1)
	I = a0
	goto k
l:
	Fn1758(m, 42, 67216)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, h, Q, R, S, T, U int32
	var i, j, g, e, V, W, X, Y, d, Z, k, f, l, aa, ab int32
	var c, ac, ad, n, ae, af, o, ag, ah, ai, p, aj, ak, al, am, an int64
	var ao, ap, q, r, aq, ar, s, t, u, v, w, as, at, au, x, y int64
	var z, av, aw, ax, A, B, C, D, ay, az, E int64
	var F, aA, aB, aC, aD float64
	G = m.G0
	b = G - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(H-(b+480)) < 131073 {
		goto c
	}
	Fn390(m, b+480)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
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
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	Fn1867(m, b+384, b+256, 83216, 1209504)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l1))) = F
	if base.I32_wrap_i64(n) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto b
	}
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn1867(m, b+464, b+240, 83928, 1209576)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag
	if base.I32_wrap_i64(o) != 7 {
		goto e
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		goto b
	}
e:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	Fn1867(m, b+448, b+224, 83944, 1209648)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aj
	if base.I32_wrap_i64(p) != 7 {
		goto f
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto b
	}
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Fn1867(m, b+432, b+208, 83984, 1209720)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn1157(m, l1, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P != 0 {
		goto g
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto b
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 72 {
		goto h
	}
	if h == 0 {
		goto i
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn529(m, b+416, b+112, 304, b+96, 1209792, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[1]))))
	g = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	if uint32(V) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2]))) = e + j
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(e)>>4)))) = uint8(X)
	d = e
l:
	Z = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	f = k + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	l = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	base.MemoryFill(m, k+l, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(U+d))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(d)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	y = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1162(m, b+384, b+80, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1162(m, b+384, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2528
	return
a:
	return
i:
	Fn1758(m, 42, 67216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aD))
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn610(m, b+384, b+160, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	Y = Fn1760(m, j, 72)
	a = m.M
	d = Y
	goto l
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, p, b, c, W, X, e, F, aZ, f, Y, q, G, a0, Z int32
	var aa, d, ab, ac, ad, H, ae, af, r, h, a1, i, a2, ag, ah, a3 int32
	var ai, a4, aj, ak, a5, al, a6, am, an, a7, ao, a8, I, J, s, t int32
	var ap, a9, ba, aq, ar, K, u, v, as, L, bb, w, j, bc, k, bd int32
	var at, au, be, av, bf, aw, ax, bg, ay, bh, az, aA, bi, aB, bj, N int32
	var aC, x, aD, aE, bk, aF, bl, aG, O, y, P, aH, Q, z, R, A int32
	var S, bm, B, l, bn, n, bo, aI, aJ, bp, aK, bq, aL, aM, br, aN int32
	var bs, aO, aP, bt, aQ, bu, T, aR, C, aS, aT, bv, aU, bw, aV, aW int32
	var aX, U, D, bx, aY, V, E int32
	_ = aZ
	g = l0 + 1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l1-l0) < 50 {
		goto i
	}
	W = 0
	X = W - b
	e = b & 3
	F = b & -4
	aZ = base.B2i32(uint32(b) < 4)
	f = g
	Y = W
j:
	if uint32(l1) <= uint32(f) {
		d = f
		goto d
	}
	q = c
	G = f
k:
	a0 = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, q+b*f, q+b*(f+-1), o)
	a = m.M
	if a0 < 0 {
		d = G
		goto d
	}
	Z = 1
	aa = G + Z
	if l1 != aa {
		q = q + b
		G = aa
		goto k
	}
	E = Z
a:
	return E
i:
	if uint32(l1) <= uint32(g) {
		V = g
		goto e
	}
	U = g
	D = c
l:
	bx = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, D+b*g, D+b*l0, o)
	a = m.M
	if bx < 0 {
		V = U
		goto e
	}
	aY = U + 1
	if l1 != aY {
		U = aY
		D = D + b
		goto l
	}
	V = l1
e:
	E = base.B2i32(V == l1)
	goto a
d:
	ab = base.B2i32(l1 == d)
	if l1 == d {
		E = ab
		goto a
	}
	ac = d * b
	ad = c + ac
	H = d + -1
	ae = H * b
	af = c + ae
	if b == 0 {
		goto f
	}
	if uint32(b) < 4 {
		J = 0
		goto m
	}
	r = 0
n:
	h = ad + r
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = af + r
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a1)
	ag = 1
	ah = h + ag
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = i + ag
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(a3)
	aj = 2
	ak = h + aj
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = i + aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a5)
	am = 3
	an = h + am
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = i + am
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(a7)
	I = r + 4
	if F != I {
		r = I
		goto n
	}
	if e == 0 {
		goto f
	}
	J = I
m:
	s = c + (J + ac)
	t = c + (J + ae)
	ap = e
o:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a9)
	aq = 1
	ar = ap + -1
	if ar != 0 {
		s = s + aq
		t = t + aq
		ap = ar
		goto o
	}
f:
	if uint32(d-l0) < 2 {
		goto b
	}
	if uint32(H) <= uint32(l0) {
		goto b
	}
	K = H
	u = af
	v = c + b*(d+-2)
p:
	as = -1
	L = K + as
	bb = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c+K*b, c+L*b, o)
	a = m.M
	if as < bb {
		goto b
	}
	if b == 0 {
		goto g
	}
	if uint32(b) < 4 {
		aC = 0
		goto q
	}
	w = 0
r:
	j = u + w
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = v + w
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bc)
	at = 1
	au = j + at
	be = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = k + at
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(be)
	aw = 2
	ax = j + aw
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = k + aw
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bg)
	az = 3
	aA = j + az
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = k + az
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bi)
	N = w + 4
	if F != N {
		w = N
		goto r
	}
	if e == 0 {
		goto g
	}
	aC = N
q:
	x = aC
	aD = e
s:
	aE = u + x
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aF = v + x
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bk)
	aG = aD + -1
	if aG != 0 {
		x = x + 1
		aD = aG
		goto s
	}
g:
	if uint32(l0) < uint32(L) {
		K = L
		u = u + X
		v = v + X
		goto p
	}
b:
	if uint32(l1-d) < 2 {
		goto c
	}
	O = d + 1
	if uint32(l1) <= uint32(O) {
		goto c
	}
	P = O
	Q = d
	R = ad
	S = c + b*O
	y = P
	aH = Q
	z = R
	A = S
t:
	bm = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c+y*b, c+aH*b, o)
	a = m.M
	if -1 < bm {
		goto c
	}
	if b == 0 {
		goto h
	}
	if uint32(b) < 4 {
		aR = 0
		goto u
	}
	B = 0
v:
	l = A + B
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = z + B
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bn)
	aI = 1
	aJ = l + aI
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aK = n + aI
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bp)
	aL = 2
	aM = l + aL
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = n + aL
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(br)
	aO = 3
	aP = l + aO
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = n + aO
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(bt)
	T = B + 4
	if F != T {
		B = T
		goto v
	}
	if e == 0 {
		goto h
	}
	aR = T
u:
	C = aR
	aS = e
w:
	aT = A + C
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = z + C
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bv)
	aV = aS + -1
	if aV != 0 {
		C = C + 1
		aS = aV
		goto w
	}
h:
	aW = y + 1
	if aW != l1 {
		P = aW
		Q = y
		R = z + b
		S = A + b
		y = P
		aH = Q
		z = R
		A = S
		goto t
	}
c:
	aX = Y + 1
	if aX != 5 {
		f = d
		Y = aX
		goto j
	}
	E = ab
	goto a
}
func Fn401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, U, V, q, r, W, X, Y, Z, aa, ab, s, t int32
	var u, l, h, ac, ad, ae, g, i, v, af, w, ag, n, x, y, ah int32
	var ai, z, aj, ak, al, am, an int32
	var d, ao, ap, aq, ar, A, as, at, au, av, B, aw, ax, ay, az, aA int64
	var aB, aC, aD, f, C, aE, aF, aG, aH, j, aI, aJ, aK, aL, aM, aN int64
	var D, E, F, G, H, k, I, e, J, aO, aP, aQ, K, L, aR, aS int64
	var aT, o, aU, aV, aW, aX, aY, aZ int64
	var N, O, P, Q, c, a0, p float64
	_, _ = W, X
	R = m.G0
	b = R - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(S-(b+592)) < 131073 {
		goto d
	}
	Fn390(m, b+592)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	Fn789(m, b+576, b+352, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+576))
	A = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	if base.I32_wrap_i64(A) != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn789(m, b+576, b+320, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+576))
	B = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if B != 1 {
		goto i
	}
	q = base.F64_ne(O, float64(0))
	if q != 0 {
		goto b
	}
	if q != 0 {
		goto j
	}
	P = float64(0)
k:
	p = P
	o = 2
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al == 0 {
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn794(m, b+384, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	m.G0 = b + 2640
	return
a:
	return
l:
	Fn1758(m, 42, 63776)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = 0
	aw = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	X = 8
	ax = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn789(m, b+544, b+288, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	Fn1166(m, b+528, b+256, b+240, b+224, b+208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Fn1159(m, b+512, b+192, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[1]))))
	l = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	if uint32(ac) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))) = h + u
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(h)>>4)))) = uint8(t)
	g = h
n:
	i = ab + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	v = b + 144
	c = *(*float64)(unsafe.Add(a, uint32(v)))
	D = *(*int64)(unsafe.Add(a, uint32(v)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto c
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto p
	}
	G = F
q:
	k = G
g:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	z = ai + g
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	if k == 0 {
		goto r
	}
	I = k
s:
	*(*int64)(unsafe.Add(a, uint32(z+ah)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn579(m, b+496, b+128, b+112, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = 4678994821744951296
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn1161(m, b+384, b+64, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = a0
	o = aT
	goto f
i:
	if base.I32_wrap_i64(B) != 1 {
		goto b
	}
	r = base.I32_trunc_sat_f64_u(O)
	if r != 0 {
		goto b
	}
	if r != 0 {
		goto t
	}
	Q = float64(0)
u:
	p = Q
	o = 2
	goto f
j:
	P = float64(1)
	goto k
t:
	Q = float64(1)
	goto u
m:
	ae = Fn1760(m, u, t)
	a = m.M
	g = ae
	goto n
c:
	k = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
v:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
w:
	k = base.I64_extend_i32_u(y) | -2212217395085312
	goto g
p:
	G = 9221120237041090560
	goto q
h:
	af = 0
	w = Fn1738(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	n = w + ag
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto x
	}
	x = 2
y:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	y = w
	goto w
x:
	x = 1
	goto y
r:
	I = -2243003720663040
	goto s
}
func Fn437(m *base.Module, l0 int32) {
	a := m.M
	var r, S, b, s, k, t, T, U, V, g, W, X, Y, u, v, Z int32
	var aa, w, l, n, e, x, ab, ac, y, ad, z, ae, A, B, d, C int32
	var af, ag, D, E, o, h, ah, ai, aj, ak, f, al, F, i, G, am int32
	var an, ao, ap, aq, ar, as, at, au, H, I, p, J, K, av, q, aw int32
	var ax int32
	var c, ay, az, aA, aB, aC, aD, L, aE, aF, aG, j, N, aH, aI, aJ int64
	var aK, aL, aM, aN, O, P, aO, aP, aQ, aR, aS, Q int64
	var aT, R float64
	_, _, _ = Y, aa, ab
	r = 0
	S = m.G0
	b = S - 2496
	m.G0 = b
	s = -1
	k = r
	t = r
f:
	if s == 1 {
		d = k
		C = t
		goto b
	}
	if 33030144 <= uint32(b+432) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(T-(b+432)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = k
	Fn390(m, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	aT = *(*float64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	V = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = V
	g = b + 408
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	Fn433(m, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	Fn433(m, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = v
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	if u < Z {
		z = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	aa = 0
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	if w <= l {
		x = l
		goto g
	}
	n = l
h:
	if n != 0 {
		goto i
	}
	e = 8
j:
	if e < w {
		n = e
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = e
	x = e
g:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	y = Fn386(m, ac, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = y
	if y != 0 {
		goto k
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2496
	return
a:
	au = int32(m.ExcTag)
	aS = int64(m.ExcVals[0])
	m.ExcPending = 0
	if au == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
b:
	if C != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	ay = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn1867(m, b+352, b+168, 64664, 1051312)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn1160(m, b+336, b+152, b+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	D = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[1]))))
	o = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	if uint32(ah) <= uint32(h) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2]))) = h + E
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = 72
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(aj)
	f = h
q:
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	i = F + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	G = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, F+G, int32(0), int32(32))
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(an+f))) = am
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	R = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	Fn611(m, b+272, b+120, b+104)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	aL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn1703(m, b+256, b+88, b+72, b+56, b+40)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
r:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = ar + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn432(m, b+208, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn432(m, b+192, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
d:
	ae = *(*int32)(unsafe.Add(a, _consts[55]))
	A = ae + z*164 + -164
	B = b + 188
	if B == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	d = g
	C = 0
	goto b
k:
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	z = ad
	goto d
i:
	e = n << 1
	goto j
s:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	goto r
p:
	ak = Fn1760(m, E, 72)
	a = m.M
	f = ak
	goto q
m:
	H = int32(aS)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 188
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if K == 0 {
		goto e
	}
	if J == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if av == J {
		goto t
	}
	q = 0
u:
	if q != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(b)+2492))
		s = q
		k = aw
		t = I
		goto f
	}
	Fn22(m, p, I)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = K
	goto u
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, B, aj, ak, k, l, al, e, C, n, D, o, am, an, ao int32
	var f, ap, p, E, aq, F, ar, G, H, q, g, as, at, au, av, h int32
	var aw, ax, i, I, J, K, ay, r, L, az, aA, aB, N, s, t, aC int32
	var aD, aE, j, aF, u, O, aG, c, aH, aI int32
	var v, w, d, aJ, aK, aL, aM, aN, aO, P, Q, aP, aQ, x, R, S int64
	var aR, aS, aT, aU, aV, aW, T, U, aX, aY, V, aZ, a0, a1, a2, W int64
	var a3, a4, y, X, Y, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, Z, aa, ab, ac, z, bh, bi, ad, ae, af, ag, ah float64
	var A, bj float64
	ai = m.G0
	b = ai - 368
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto p
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = base.I32_trunc_sat_f64_u(bd)
	if v != 7 {
		goto g
	}
	if B != 0 {
		goto g
	}
p:
	aj = Fn690(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(aj)
h:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(bf)
	if base.B2i32(P != 6)|base.B2i32(e != 57248) != 1 {
		goto i
	}
	C = 0
	if base.B2i32(P != 0)|base.B2i32(e != C) == C {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n&-129 == 67 {
		goto c
	}
	if n < 6 {
		goto c
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bg) != D) == D {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Q+-1) {
		goto q
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		c = l2
		goto a
	}
	if e != 57248 {
		goto j
	}
	c = l2
a:
	bb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 368
	return
i:
	Fn1758(m, 42, 40696)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1758(m, 42, 5200)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = base.I32_wrap_i64(v)
	if k < 6 {
		goto l
	}
	if base.B2i32(B == 0)&base.B2i32(k == 7) != 0 {
		goto l
	}
	if k|128 != 195 {
		goto h
	}
l:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto k
	}
	if w != 7 {
		goto r
	}
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto k
	}
r:
	l = base.I32_wrap_i64(w)
	if uint32(l+-1) < 2 {
		goto m
	}
	if l == 195 {
		goto m
	}
	if l != 67 {
		goto s
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn896(m, b+320, b+256, b+240, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
t:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aO
	goto h
b:
	return
s:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	goto t
c:
	F = b + 352
	ar = 2
	G = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[1]))))
	q = G * 12
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	if uint32(as) <= uint32(g) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))) = g + H
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(g)>>4)))) = uint8(au)
	h = g
v:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(h)
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	i = ax + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ar)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	I = h + 16
	J = 2147483647
	if uint32(I) < uint32(J) {
		goto w
	}
	K = J
x:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 7
	bi = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bi))
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn807(m, b+352, b+208, b+192, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	ad = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ad
	r = base.I32_wrap_i64(V)
	if r&-129 == 67 {
		goto n
	}
	if r < 6 {
		goto n
	}
	L = 0
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == L) == L {
		goto y
	}
n:
	az = Fn656(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(az)
y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	Fn816(m, b+352, b+176, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(W+-1) {
		goto z
	}
	N = b + 304
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		c = N
		goto a
	}
	if e != 57248 {
		goto o
	}
	c = N
	goto a
j:
	R = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn807(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if p&-129 == 67 {
		c = l2
		goto a
	}
	if p < 6 {
		c = l2
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = 0
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bh) != E) == E {
		c = l2
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn816(m, b+320, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = l2
	goto a
q:
	if Q == 0 {
		c = l2
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	o = b + 64
	x = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if x != 1 {
		goto A
	}
	ab = *(*float64)(unsafe.Add(a, uint32(o)))
	ac = float64(0)
	f = base.F64_gt(ab, ac) | base.F64_lt(ab, ac)
d:
	if f == 0 {
		c = l2
		goto a
	}
	if e == 57248 {
		c = l2
		goto a
	}
	goto j
A:
	z = *(*float64)(unsafe.Add(a, uint32(o)))
	if x&-129 == 67 {
		am = 0
		an = *(*int32)(unsafe.Add(a, _consts[5]))
		ao = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(z))))
		f = base.B2i32(ao != am)
		goto d
	}
	if x == 4 {
		f = base.F64_ne(z, float64(0))
		goto d
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto d
u:
	av = Fn1760(m, H, 7)
	a = m.M
	h = av
	goto v
w:
	K = I
	goto x
o:
	X = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn807(m, b+352, b+128, b+112, 132808088)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if u&-129 == 67 {
		goto e
	}
	if u < 6 {
		goto e
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	O = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bj) != O) == O {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn816(m, b+320, b+96, b+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
e:
	c = b + 304
	goto a
z:
	s = b + 304
	if W == 0 {
		c = s
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	t = b + 144
	y = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if y != 1 {
		goto B
	}
	ag = *(*float64)(unsafe.Add(a, uint32(t)))
	ah = float64(0)
	j = base.F64_gt(ag, ah) | base.F64_lt(ag, ah)
f:
	if j == 0 {
		c = s
		goto a
	}
	if e == 57248 {
		c = s
		goto a
	}
	goto o
B:
	A = *(*float64)(unsafe.Add(a, uint32(t)))
	if y&-129 == 67 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[5]))
		aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(A))))
		j = base.B2i32(aE != aC)
		goto f
	}
	if y == 4 {
		j = base.F64_ne(A, float64(0))
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto f
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, y, L, ax, N, ay, r, h, O, j, s, k, az, P, Q int32
	var R, S, z, A, T, U, t, aA, aB, aC, B, aD, aE, aF, u, aG int32
	var C, V, aH, aI, aJ, W, X, Y, D, v, aK, aL, aM, E, F, aN int32
	var aO, aP, w, aQ, G, Z, aR int32
	var l, aS, g, aT, x, aa, aU, e, ab, ac, ad, ae, H, aV, aW, f float64
	var af, ag, ah, ai, I, aX, aY, c float64
	var i, aj, ak, aZ, a0, n, a1, a2, al, am, a3, a4, a5, a6, o, an int64
	var a7, a8, J, p, ao, ap, a9, ba, bb, bc, bd, be, aq, ar, as, at int64
	var bf, bg, K, q, au, av, bh, bi, bj, bk, bl, bm, d int64
	aw = m.G0
	b = aw - 272
	m.G0 = b
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = base.I32_wrap_i64(i)
	if y&-129 == 67 {
		g = l
		n = i
		goto c
	}
	if y < 6 {
		g = l
		n = i
		goto c
	}
	L = 0
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(l) != L) == L {
		g = l
		n = i
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	aj = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	Fn795(m, b+224, b+192, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	g = aS
	n = a0
c:
	N = base.I32_wrap_i64(n)
	if N != 4 {
		goto k
	}
	if base.F64_lt(g, float64(2.251799813685248e+15)) != 0 {
		e = g
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	r = ay + base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+4))
	O = 2
	j = r + 4 + h<<(uint(O)%32)
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if h != O {
		goto l
	}
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	x = base.F64_convert_i64_u(base.I64_extend_i32_u(s)<<32 | a1)
h:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA != 0 {
		goto m
	}
	aa = x
n:
	e = aa
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 0 {
		goto o
	}
	o = 1
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(o) < uint64(an+-1) {
		goto p
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto i
	}
	c = e
	d = o
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 272
	return
b:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = g
	if N != 1 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
r:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aU
	goto g
l:
	if !(3 <= uint32(h)) {
		x = base.F64_convert_i32_u(s)
		goto h
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	al = base.I64_extend_i32_u(s)<<32 | a2
	k = base.I32_clz(s)
	if k != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	Q = az
	am = al
t:
	R = Q << (uint(k) % 32)
	S = base.B2i32(R != 0)
	if h == 3 {
		t = S
		goto d
	}
	if R != 0 {
		t = S
		goto d
	}
	z = r + 8
	A = 3
u:
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	U = base.B2i32(T != 0)
	if T != 0 {
		t = U
		goto d
	}
	if base.B2i32(uint32(h+-1) <= uint32(A)) == 0 {
		z = z + 4
		A = A + 1
		goto u
	}
	t = U
d:
	aT = Fn357(m, base.F64_convert_i64_u(am|base.I64_extend_i32_u(t)), h<<5-k+-64)
	a = m.M
	x = aT
	goto h
s:
	P = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	Q = P
	am = al<<(uint(base.I64_extend_i32_u(k))%64) | base.I64_extend_i32_u(int32(uint32(P)>>(uint(32-k)%32)))
	goto t
m:
	aa = base.F64_neg(x)
	goto n
q:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn477(m, b+240, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto r
o:
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = 1
	W = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	X = 35
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(aJ)%32))+uint32(_consts[1]))))
	D = W * 12
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	aK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	if uint32(aK) <= uint32(v) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2]))) = v + Y
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(v)>>4)))) = uint8(X)
	E = v
w:
	aq = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aq) {
		goto x
	}
	ar = aq
y:
	*(*int64)(unsafe.Add(a, uint32(aI+E))) = ar
	f = base.F64_convert_i32_u(E)
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(as+-1) {
		goto z
	}
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto j
	}
	c = f
	d = 35
	goto a
i:
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aV) == 57264 {
		c = e
		d = o
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = e
	ao = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn807(m, b+256, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if C&-129 == 67 {
		c = e
		d = p
		goto a
	}
	if C < 6 {
		c = e
		d = p
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+256))
	V = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aW) != V) == V {
		c = e
		d = p
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn816(m, b+224, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = e
	d = p
	goto a
p:
	if an == 0 {
		c = e
		d = o
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	B = b + 64
	J = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if J != 1 {
		goto A
	}
	ad = *(*float64)(unsafe.Add(a, uint32(B)))
	ae = float64(0)
	u = base.F64_gt(ad, ae) | base.F64_lt(ad, ae)
e:
	if u == 0 {
		c = e
		d = o
		goto a
	}
	goto i
A:
	H = *(*float64)(unsafe.Add(a, uint32(B)))
	if J&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[5]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(H))))
		u = base.B2i32(aF != aD)
		goto e
	}
	if J == 4 {
		u = base.F64_ne(H, float64(0))
		goto e
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto e
v:
	aM = Fn1760(m, Y, X)
	a = m.M
	E = aM
	goto w
x:
	ar = 9221120237041090560
	goto y
j:
	q = 35
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aX) == 57264 {
		c = f
		d = q
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 35
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = f
	au = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn807(m, b+256, b+128, b+112, 132808088)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if G&-129 == 67 {
		c = f
		d = q
		goto a
	}
	if G < 6 {
		c = f
		d = q
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+256))
	Z = 0
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aY) != Z) == Z {
		c = f
		d = q
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn816(m, b+224, b+96, b+80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	c = f
	d = q
	goto a
z:
	at = 35
	if as == 0 {
		c = f
		d = at
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	F = b + 144
	K = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if K != 1 {
		goto B
	}
	ah = *(*float64)(unsafe.Add(a, uint32(F)))
	ai = float64(0)
	w = base.F64_gt(ah, ai) | base.F64_lt(ah, ai)
f:
	if w == 0 {
		c = f
		d = at
		goto a
	}
	goto j
B:
	I = *(*float64)(unsafe.Add(a, uint32(F)))
	if K&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[5]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(I))))
		w = base.B2i32(aP != aN)
		goto f
	}
	if K == 4 {
		w = base.F64_ne(I, float64(0))
		goto f
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(I) != 0)
	goto f
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	F = 42
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[1]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 42
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn616(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn797(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn807(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn646(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 42
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1760(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn694(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1738(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 57352 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn807(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn816(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[5]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	w = Fn1863(m, b+240, b+224)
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
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+240))
	x = base.B2i32(ak == ai)
e:
	if x == 0 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn807(m, b+320, b+208, b+192, 1769632442)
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
	Fn1170(m, l0, b+144, b+128)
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
	q = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	y = Fn1863(m, b+112, b+96)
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
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+240))
	z = base.B2i32(aq == ao)
j:
	if z == 0 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn807(m, b+352, b+80, b+64, -1308455042)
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
	Fn1170(m, b+352, b+16, b)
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
	Fn1758(m, 42, 2456)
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
	n = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Fn807(m, b+320, b+176, b+160, -1308455042)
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
	u = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn807(m, b+352, b+48, b+32, 1769632442)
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
func Fn539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bg, b, x, bh, bi, bj, bk, y, F, bl, G, bm, z, H, I, J int32
	var K, bn, L, bo, A, N, O, P, bp, bq, i, Q, R, B, k, br int32
	var bs, bt, bu, c, bv, l, S, T, bw, U, bx, V, W, by, n, j int32
	var bz, bA, X, bB, Y, Z, bC, bD, bE, bF, aa, bG, ab, ac, bH, bI int32
	var bJ, ad, ae, bK, af, ag, ah, C, o, bL, bM, bN, bO, d, bP, p int32
	var ai, aj, bQ, ak, bR, al, am, bS, q, bT, an, bU, ao, ap, bV, bW int32
	var bX, bY, aq, bZ, ar, as, b0, b1, b2, at, b3, au, b4, b5, av, b6 int32
	var aw, b7, D, ax, ay, az, aA, b8, aB, b9, E, aC, aD, aE, ca, cb int32
	var cc, cd int32
	var ce, e, f, aF, aG, g, h float64
	var cf, cg, aH, aI, ch, ci, cj, ck, aJ, aK, aL, aM, aN, r, aO, cl int64
	var cm, aP, aQ, aR, aS, aT, s, aU, t, aV, aW, cn, co, cp, cq, cr int64
	var aX, cs, ct, cu, cv, aY, cw, cx, cy, cz, aZ, a0, a1, cA, cB, cC int64
	var cD, a2, a3, a4, a5, a6, u, a7, cE, cF, a8, a9, ba, bb, bc, v int64
	var bd, w, be, bf, cG, cH, cI, cJ int64
	_ = bz
	bg = m.G0
	b = bg - 368
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x&-129 == 67 {
		goto b
	}
	if x < 6 {
		goto b
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ce) == 0) != 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	Fn531(m, b+352, b+256)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 6 {
		goto s
	}
	aH = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn789(m, b+352, b+240, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bk != 6 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62]))) = 2
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[63]))) = 4506417125916672
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	F = b + 208
	e = *(*float64)(unsafe.Add(a, uint32(F)))
	aJ = *(*int64)(unsafe.Add(a, uint32(F)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto c
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	aL = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aL) {
		goto v
	}
	aM = aL
w:
	r = aM
i:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[63]))) = 1
	if r == 0 {
		goto x
	}
	aO = r
y:
	*(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[64]))) = aO
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	K = b + 192
	f = *(*float64)(unsafe.Add(a, uint32(K)))
	aP = *(*int64)(unsafe.Add(a, uint32(K)+8))
	aQ = aP + -1
	if 3 < uint64(aQ) {
		goto d
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	aR = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aR) {
		goto A
	}
	aS = aR
B:
	s = aS
j:
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[63]))) = 2
	if s == 0 {
		goto C
	}
	aU = s
D:
	*(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[65]))) = aU
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63]))) = 2
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	aV = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	cn = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	Fn1703(m, l0, b+176, b+160, b+144, b+128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
E:
	m.G0 = b + 368
	return
F:
	Fn1758(m, 42, 38880)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1758(m, 42, 38880)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 39672)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[1]))))
	B = Q * 12
	k = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	br = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if uint32(br) <= uint32(k) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))) = k + R
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = 37
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(k)>>4)))) = uint8(bt)
	c = k
H:
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bv+c))) = bq
	l = c + 32
	S = 0
I:
	T = 0
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	U = bw + l
	*(*uint8)(unsafe.Add(a, uint32(U+-16))) = uint8(T)
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(U+-24))) = aX
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	V = bx + l
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(V+-8))) = aX
	W = S + 2
	if 2 != W {
		l = l + 32
		S = W
		goto I
	}
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(by+c)+4)) = 2
	n = i + c
	j = base.I32_wrap_i64(cr)
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aF
	bz = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		goto e
	}
	bA = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	if X == bA {
		goto e
	}
	if uint32(c) < uint32(X) {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = int32(uint32(c) >> 5)
	Z = bB + Y&134217472 + Y&224
	cs = *(*int64)(unsafe.Add(a, uint32(Z)))
	ct = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if cs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ct^-1) == 0 {
		goto e
	}
J:
	bC = *(*int32)(unsafe.Add(a, _consts[13]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(c)>>9)))) = uint8(bD)
e:
	bE = 6
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = aG
	bF = 0
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if aa == bF {
		goto k
	}
	if uint32(c) < uint32(aa) {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = int32(uint32(c) >> 5)
	ac = bG + ab&134217472 + ab&224
	cu = *(*int64)(unsafe.Add(a, uint32(ac)))
	cv = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if cu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cv^-1) == 0 {
		goto k
	}
K:
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(c)>>9)))) = uint8(bI)
k:
	bJ = 0
	ad = *(*int32)(unsafe.Add(a, _consts[66]))
	ae = Fn1738(m, bJ, 6)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	af = ae + bK
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(af))) = ad + 5
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[1]))))
	C = ag * 12
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	if uint32(bL) <= uint32(o) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2]))) = o + ah
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	bN = 37
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(o)>>4)))) = uint8(bN)
	d = o
M:
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bP+d))) = 0
	p = d + 32
	ai = 0
N:
	aj = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = bQ + p
	*(*uint8)(unsafe.Add(a, uint32(ak+-16))) = uint8(aj)
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(ak+-24))) = aY
	bR = *(*int32)(unsafe.Add(a, _consts[5]))
	al = bR + p
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(al+-8))) = aY
	am = ai + 2
	if 2 != am {
		p = p + 32
		ai = am
		goto N
	}
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bS+d)+4)) = 2
	q = i + d
	*(*uint8)(unsafe.Add(a, uint32(q)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = aF
	if uint32(j) < 3 {
		goto f
	}
	bT = 0
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	if an == bT {
		goto f
	}
	if uint32(d) < uint32(an) {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = int32(uint32(d) >> 5)
	ap = bU + ao&134217472 + ao&224
	cw = *(*int64)(unsafe.Add(a, uint32(ap)))
	cx = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	if cw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cx^-1) == 0 {
		goto f
	}
O:
	bV = *(*int32)(unsafe.Add(a, _consts[13]))
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(d)>>9)))) = uint8(bW)
f:
	bX = 6
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bX)
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = aG
	bY = 0
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	if aq == bY {
		goto l
	}
	if uint32(d) < uint32(aq) {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = int32(uint32(d) >> 5)
	as = bZ + ar&134217472 + ar&224
	cy = *(*int64)(unsafe.Add(a, uint32(as)))
	cz = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if cy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cz^-1) == 0 {
		goto l
	}
P:
	b0 = *(*int32)(unsafe.Add(a, _consts[13]))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(d)>>9)))) = uint8(b1)
l:
	b2 = 0
	at = Fn1738(m, b2, 6)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	au = at + b3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(au))) = ad + 7
	aZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(at)
	a0 = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn789(m, b+352, b+112, b+96)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if b5 != 6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62]))) = 2
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))) = 4506417125916672
	cC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	av = b + 80
	g = *(*float64)(unsafe.Add(a, uint32(av)))
	a2 = *(*int64)(unsafe.Add(a, uint32(av)+8))
	a3 = a2 + -1
	if 3 < uint64(a3) {
		goto g
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	a4 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a4) {
		goto R
	}
	a5 = a4
S:
	u = a5
m:
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[63]))) = 1
	if u == 0 {
		goto T
	}
	a7 = u
U:
	*(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[64]))) = a7
	cE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	aA = b + 64
	h = *(*float64)(unsafe.Add(a, uint32(aA)))
	a8 = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto h
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	ba = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ba) {
		goto W
	}
	bb = ba
X:
	v = bb
n:
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[63]))) = 2
	if v == 0 {
		goto Y
	}
	bd = v
Z:
	*(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[65]))) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))) = 2
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	be = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	cG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto E
c:
	r = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
u:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
aa:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ab:
	r = base.I64_extend_i32_u(I) | -2212217395085312
	goto i
v:
	aM = 9221120237041090560
	goto w
o:
	bl = 0
	G = Fn1738(m, bl, 4)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	z = G + bm
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aN) < 4294967296 {
		goto ac
	}
	H = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = H
	I = G
	goto ab
ac:
	H = 1
	goto ad
x:
	aO = -2243003720663040
	goto y
d:
	s = aP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
ae:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
af:
	s = base.I64_extend_i32_u(O) | -2212217395085312
	goto j
A:
	aS = 9221120237041090560
	goto B
p:
	bn = 0
	L = Fn1738(m, bn, 4)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	A = L + bo
	aT = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(f, float64(0))
	if uint64(aT) < 4294967296 {
		goto ag
	}
	N = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = N
	O = L
	goto af
ag:
	N = 1
	goto ah
C:
	aU = -2243003720663040
	goto D
G:
	bu = Fn1760(m, R, 37)
	a = m.M
	c = bu
	goto H
L:
	bO = Fn1760(m, ah, 37)
	a = m.M
	d = bO
	goto M
g:
	u = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto m
Q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aj:
	u = base.I64_extend_i32_u(ay) | -2212217395085312
	goto m
R:
	a5 = 9221120237041090560
	goto S
q:
	b6 = 0
	aw = Fn1738(m, b6, 4)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	D = aw + b7
	a6 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(a6) < 4294967296 {
		goto ak
	}
	ax = 2
al:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ax
	ay = aw
	goto aj
ak:
	ax = 1
	goto al
T:
	a7 = -2243003720663040
	goto U
h:
	v = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
am:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	aD = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
an:
	v = base.I64_extend_i32_u(aD) | -2212217395085312
	goto n
W:
	bb = 9221120237041090560
	goto X
r:
	b8 = 0
	aB = Fn1738(m, b8, 4)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	E = aB + b9
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(h, float64(0))
	if uint64(bc) < 4294967296 {
		goto ao
	}
	aC = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aC
	aD = aB
	goto an
ao:
	aC = 1
	goto ap
Y:
	bd = -2243003720663040
	goto Z
}
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	p = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn795(m, b+336, b+80, b+64)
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
	Fn796(m, l0, b+32, b+16, b)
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
	Fn789(m, b+320, b+160, b+144)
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
	Fn1758(m, 42, 38200)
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
	Fn716(m, l0, b+128, b+112, b+96)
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
	Fn694(m, b+336, b+48)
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
	aB = Fn1850(m, b+288, b+272)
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
	Fn584(m, b+320, b+224, b+208)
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
	Fn789(m, b+320, b+256, b+240)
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
	D = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn789(m, b+304, b+192, b+176)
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
		Fn1739(m, c, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bD, r, z, aq, ar, bE, bF, bG, H, bH, k, as, A, i, l, at int32
	var c, bI, bJ, au, bK, av, aw, j, ax, ay, az, bL, n, s, bM, bN int32
	var bO, I, bP, aA, J, B, bQ, bR, aB, bS, bT, bU, bV, aC, aD, K int32
	var C, bW, bX, bY, aE, bZ, o, t, b0, b1, b2, L, b3, aF, N, D int32
	var b4, b5, aG, b6, b7, b8, b9, E, b, aH, g, ca, cb, aI, cc, aJ int32
	var aK, h, O, cd, aL, aM, aN, u, ce, cf, cg, aO, aP, P, Q, aQ int32
	var aR, R, ch, aS, aT, S, ci, aU, aV, T, cj, aW, aX, U, ck, aY int32
	var V, W, cl, aZ, a0, cm, X, a1, a2, v, a3, a4, Y, a5, Z, w int32
	var a6, aa, p int32
	var a7, cn, co, a8, ab, cp, cq, a9, ba, ac, bb, ad, bc, bd, F, be int64
	var bf, bg, cr, cs, ct, bh, ae, cu, cv, bi, bj, af, bk, ag, bl, bm int64
	var G, bn, bo, bp, cw int64
	var cx, cy, bq, cz, br, x, ah, d, bs, ai, bt, bu, bv, aj, e, ak float64
	var f, bw, al, bx, by, bz, am, an, bA, ao, ap, y, bB, bC, q float64
	_, _, _, _, _, _ = bN, bS, bV, b1, b6, b9
	bD = m.G0
	r = bD - 16
	m.G0 = r
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = base.I32_wrap_i64(a7)
	if z == 9 {
		goto t
	}
	if z&-129 == 67 {
		goto a
	}
	if z < 6 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = base.I32_trunc_sat_f64_u(cx)
	ar = 0
	if base.B2i32(a7&4294967295 != 7)|base.B2i32(aq != ar) == ar {
		goto a
	}
	Fn714(m, r, 9)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if z != bF {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(r)))
	if aq != base.I32_trunc_sat_f64_u(cy) {
		goto a
	}
	p = 195
	q = float64(40736)
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(p) & 255
	m.G0 = r + 16
	return
t:
	H = 195
	bq = float64(40736)
	bH = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = k + base.I32_trunc_sat_f64_u(cz)
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	if A == bH {
		p = H
		q = bq
		goto b
	}
	i = k + A
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		p = H
		q = bq
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+22)))
	br = base.F64_convert_i32_s(A)
	if 1 <= l {
		goto u
	}
	p = at
	q = br
	goto b
a:
	Fn1758(m, 42, 40744)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return
u:
	x = base.F64_convert_i32_u(A)
	c = 0
v:
	if c < 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = base.F64_convert_i32_s(bI)
	if base.F64_lt(base.F64_convert_i32_u(c), ah) == 0 {
		goto w
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+c)+4)))
	j = bJ
i:
	if 91 < j {
		goto x
	}
	switch j + -10 {
	case 0, 3:
		goto j
	case 1, 2:
		w = c
		goto c
	default:
	}
	if j != 47 {
		w = c
		goto c
	}
j:
	ax = l * 6
	ay = ax + 8
	if uint32(ay) < 8193 {
		goto y
	}
	az = 195
	bL = m.G0
	n = bL - 32
	m.G0 = n
	s = ay
k:
	bM = *(*int32)(unsafe.Add(a, _consts[11]))
	if bM != 0 {
		goto z
	}
	Fn1762(m)
	a = m.M
	goto k
A:
	p = at
	q = br
	goto b
h:
	aj = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(aj, float64(0)) != 0 {
		goto B
	}
	av = 2147483647
C:
	if base.F64_ne(aj, aj) != 0 {
		goto D
	}
	aw = av
E:
	j = aw
	goto i
w:
	d = base.F64_convert_i32_s(c)
	if base.F64_gt(ah, d) == 0 {
		goto F
	}
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) != 0 {
		bu = d
		goto G
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		au = 0
		goto H
	}
	bs = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), bs)), d)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto I
	}
	bt = ai
J:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
H:
	bu = base.F64_convert_i32_s(au)
G:
	bv = base.F64_add(bu, x)
K:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bv))+4)))
	j = bK
	goto i
F:
	if base.F64_le(ah, d) != 0 {
		goto h
	}
	bv = base.F64_add(x, d)
	goto K
I:
	bt = base.F64_add(ai, bs)
	goto J
B:
	av = -2147483648
	goto C
D:
	aw = 0
	goto E
c:
	a6 = w + 1
	if a6 < w {
		goto L
	}
	aa = a6
M:
	if aa < l {
		c = aa
		goto v
	}
	goto A
x:
	if j == 92 {
		goto N
	}
	if 2 <= uint32(j+-8232) {
		w = c
		goto c
	}
	goto j
N:
	w = c + 1
	goto c
e:
	b = k + E
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	g = aH
	e = float64(0)
O:
	if g < 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = base.F64_convert_i32_s(ca)
	if base.F64_lt(base.F64_convert_i32_u(g), ak) == 0 {
		goto P
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+g)+4)))
	h = cb
m:
	switch h + -91 {
	case 0:
		ap = float64(1)
		goto f
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
	if h != 47 {
		goto n
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = 12124
	*(*uint16)(unsafe.Add(a, uint32(b+R)+4)) = uint16(ch)
	aS = -2
	if aS < R {
		goto S
	}
	aT = aS
T:
	y = e
	v = aT + 2
d:
	a3 = g
	bB = y
	a4 = v
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	Y = a3
	bC = bB
V:
	a5 = Y + 1
	if a5 < Y {
		goto W
	}
	Z = a5
X:
	if Z < l {
		g = Z
		e = bC
		goto O
	}
	p = H
	q = base.F64_convert_i32_u(E)
	goto b
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+15)>>3))+uint32(_consts[67]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[1]))))
	K = aC * 12
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	if uint32(bW) <= uint32(C) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2]))) = C + aD
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	bY = 195
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(C)>>4)))) = uint8(bY)
	E = C
	goto e
Z:
	E = aB
	goto e
aa:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	cr = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cr) >> 20)
	bU = *(*int32)(unsafe.Add(a, _consts[70]))
	bV = Fn1732(m, bU, 33561946, n)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2]))) = B + aA
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(B)>>4)))) = uint8(az)
	aB = B
	goto o
z:
	bN = 0
	cn = *(*int64)(unsafe.Add(a, _consts[71]))
	co = *(*int64)(unsafe.Add(a, _consts[72]))
	a8 = cn + co
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cp = *(*int64)(unsafe.Add(a, _consts[74]))
	if cp < 51 {
		ad = ab
		goto ac
	}
	cq = *(*int64)(unsafe.Add(a, _consts[75]))
	a9 = cq << 1
	ba = 134217728
	if a9 < ba {
		goto ad
	}
	ac = ba
ae:
	if ab < ac {
		goto af
	}
	bb = ab
ag:
	ad = bb
ac:
	bc = 134217728
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bd) < uint64(bc) {
		goto ah
	}
	F = 0
ai:
	be = 1048576
	if uint64(be) < uint64(F) {
		goto aj
	}
	bf = be
ak:
	if uint64(F) < uint64(ad) {
		goto al
	}
	bg = ad
am:
	if a8 < bg {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn1781(m, a8)
	a = m.M
an:
	if uint32(s) < 8193 {
		goto ao
	}
	bO = Fn1782(m, s, az)
	a = m.M
	aB = bO
	goto o
ad:
	ac = a9
	goto ae
af:
	bb = ac
	goto ag
ah:
	F = int64(uint64(bc-bd) >> 2)
	goto ai
aj:
	bf = F
	goto ak
al:
	bg = bf
	goto am
ao:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[67]))))
	bP = Fn1780(m, I)
	a = m.M
	if bP == 0 {
		goto aa
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[1]))))
	J = I * 12
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	if uint32(bQ) <= uint32(B) {
		s = aA
		goto k
	}
	goto ab
Y:
	aE = 195
	bZ = m.G0
	o = bZ - 32
	m.G0 = o
	t = aD
p:
	b0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b0 != 0 {
		goto ap
	}
	Fn1762(m)
	a = m.M
	goto p
aq:
	E = aG
	goto e
ar:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = b7
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	cw = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cw) >> 20)
	b8 = *(*int32)(unsafe.Add(a, _consts[70]))
	b9 = Fn1732(m, b8, 33561946, o)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = o + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))) = D + aF
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(D)>>4)))) = uint8(aE)
	aG = D
	goto q
ap:
	b1 = 0
	cs = *(*int64)(unsafe.Add(a, _consts[71]))
	ct = *(*int64)(unsafe.Add(a, _consts[72]))
	bh = cs + ct
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cu = *(*int64)(unsafe.Add(a, _consts[74]))
	if cu < 51 {
		ag = ae
		goto at
	}
	cv = *(*int64)(unsafe.Add(a, _consts[75]))
	bi = cv << 1
	bj = 134217728
	if bi < bj {
		goto au
	}
	af = bj
av:
	if ae < af {
		goto aw
	}
	bk = ae
ax:
	ag = bk
at:
	bl = 134217728
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bm) < uint64(bl) {
		goto ay
	}
	G = 0
az:
	bn = 1048576
	if uint64(bn) < uint64(G) {
		goto aA
	}
	bo = bn
aB:
	if uint64(G) < uint64(ag) {
		goto aC
	}
	bp = ag
aD:
	if bh < bp {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn1781(m, bh)
	a = m.M
aE:
	if uint32(t) < 8193 {
		goto aF
	}
	b2 = Fn1782(m, t, aE)
	a = m.M
	aG = b2
	goto q
au:
	af = bi
	goto av
aw:
	bk = af
	goto ax
ay:
	G = int64(uint64(bl-bm) >> 2)
	goto az
aA:
	bo = G
	goto aB
aC:
	bp = bo
	goto aD
aF:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[67]))))
	b3 = Fn1780(m, L)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[1]))))
	N = L * 12
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if uint32(b4) <= uint32(D) {
		t = aF
		goto p
	}
	goto as
l:
	am = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(am, float64(0)) != 0 {
		goto aG
	}
	aJ = 2147483647
aH:
	if base.F64_ne(am, am) != 0 {
		goto aI
	}
	aK = aJ
aJ:
	h = aK
	goto m
P:
	f = base.F64_convert_i32_s(g)
	if base.F64_gt(ak, f) == 0 {
		goto aK
	}
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) != 0 {
		by = f
		goto aL
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aI = 0
		goto aM
	}
	bw = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bw)), f)
	if base.F64_lt(al, float64(0)) != 0 {
		goto aN
	}
	bx = al
aO:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bx))
aM:
	by = base.F64_convert_i32_s(aI)
aL:
	bz = base.F64_add(by, x)
aP:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bz))+4)))
	h = cc
	goto m
aK:
	if base.F64_le(ak, f) != 0 {
		goto l
	}
	bz = base.F64_add(x, f)
	goto aP
aN:
	bx = base.F64_add(al, bw)
	goto aO
aG:
	aJ = -2147483648
	goto aH
aI:
	aK = 0
	goto aJ
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(b+X)+4)) = uint8(h)
	a1 = -1
	if a1 < X {
		goto aQ
	}
	a2 = a1
aR:
	y = ap
	v = a2 + 1
	goto d
R:
	ap = float64(0)
	goto f
Q:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = 92
	*(*uint8)(unsafe.Add(a, uint32(b+O)+4)) = uint8(cd)
	aL = -1
	if aL < O {
		goto aS
	}
	aM = aL
aT:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + aN
	u = g + aN
	if l <= u {
		Y = u
		bC = e
		goto V
	}
	if g < -1 {
		goto r
	}
	an = base.F64_convert_i32_s(u)
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = base.F64_convert_i32_s(ce)
	if base.F64_lt(an, bA) == 0 {
		goto aU
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i+u)+4)))
	P = cf
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(b+Q)+4)) = uint8(P)
	aQ = -1
	if aQ < Q {
		goto aV
	}
	aR = aQ
aW:
	a3 = u
	bB = e
	a4 = aR + 1
	goto U
aS:
	aM = O
	goto aT
r:
	ao = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(ao, float64(0)) != 0 {
		goto aX
	}
	aO = 2147483647
aY:
	if base.F64_ne(ao, ao) != 0 {
		goto aZ
	}
	aP = aO
a0:
	P = aP
	goto s
aU:
	if base.F64_ge(an, bA) != 0 {
		goto r
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(base.F64_add(an, x)))+4)))
	P = cg
	goto s
aX:
	aO = -2147483648
	goto aY
aZ:
	aP = 0
	goto a0
aV:
	aR = Q
	goto aW
n:
	switch h + -10 {
	case 0:
		goto a1
	default:
	case 3:
		goto a2
	}
	if h&-2 == 8232 {
		goto a3
	}
	ap = e
	goto f
S:
	aT = R
	goto T
a2:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = 29276
	*(*uint16)(unsafe.Add(a, uint32(b+T)+4)) = uint16(cj)
	aW = -2
	if aW < T {
		goto a4
	}
	aX = aW
a5:
	y = e
	v = aX + 2
	goto d
a1:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	ci = 28252
	*(*uint16)(unsafe.Add(a, uint32(b+S)+4)) = uint16(ci)
	aU = -2
	if aU < S {
		goto a6
	}
	aV = aU
a7:
	y = e
	v = aV + 2
	goto d
a6:
	aV = S
	goto a7
a4:
	aX = T
	goto a5
a3:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = 30044
	*(*uint16)(unsafe.Add(a, uint32(b+U)+4)) = uint16(ck)
	aY = -2
	if aY < U {
		goto a8
	}
	V = aY
a9:
	W = b + V
	cl = 50
	*(*uint8)(unsafe.Add(a, uint32(W+8))) = uint8(cl)
	if h == 8232 {
		goto ba
	}
	aZ = 57
bb:
	*(*uint8)(unsafe.Add(a, uint32(W+9))) = uint8(aZ)
	a0 = 6
	cm = 12338
	*(*uint16)(unsafe.Add(a, uint32(W+a0))) = uint16(cm)
	y = e
	v = V + a0
	goto d
a8:
	V = U
	goto a9
ba:
	aZ = 56
	goto bb
aQ:
	a2 = X
	goto aR
W:
	Z = 2147483647
	goto X
L:
	aa = 2147483647
	goto M
}
func Fn590(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, f, al, am, an, ao, u, c, ap, aq, ar, as, at, G, au, av int64
	var aw, H, I, ax, ay, J, az, aA, K, L, aB, aC, N, O, aD, aE int64
	var aF, P, aG, aH, aI, Q, aJ, aK, aL, aM, aN int64
	var aO, b, aP, R, v, l, S, g, aQ, aR, aS, T, n, w, x, y int32
	var U, V, aT, aU, z, A, aV, W, aW, aX, aY, X, Y, aZ, Z, o int32
	var a0, p, q, aa, i, ab, ac, j, B, a1, C, D, a2, ad, ae, a3 int32
	var a4, a5, a6, a7, a8, a9 int32
	var ba, bb, af, r, bc, s, d, ag, bd, h, E, ah, ai, t, aj, ak float64
	var e, F float64
	k = 0
	aO = m.G0
	b = aO - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aP != 72 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(ba)
	l = R + v
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S < 1 {
		goto c
	}
	g = S + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aQ) <= uint32(g) {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(R+aR+g<<3)))
	if f == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aS != 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
f:
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	w = n + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(x) <= uint32(g) {
		z = n
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(y) <= uint32(g) {
		z = n
		goto g
	}
	if uint32(x) < uint32(y) {
		goto o
	}
	U = y
p:
	V = (U - g) << 3
	if V == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	base.MemoryFill(m, n+aT+g<<3, int32(0), V)
q:
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	z = aU
g:
	*(*int32)(unsafe.Add(a, uint32(z+v))) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
h:
	m.G0 = b + 352
	return
i:
	Fn1758(m, 42, 5200)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto i
	}
	if u != 7 {
		goto r
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto i
	}
r:
	A = base.I32_wrap_i64(u)
	if uint32(A+-1) < 2 {
		goto j
	}
	if A == 195 {
		goto j
	}
	if A != 67 {
		goto s
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	Fn896(m, b+304, b+224, b+208, b+192)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
t:
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	af = *(*float64)(unsafe.Add(a, uint32(b)+256))
	W = base.I32_wrap_i64(G)
	if W != 72 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(af))))
	e = base.F64_convert_i32_u(aX)
b:
	if base.F64_ne(e, float64(0)) != 0 {
		goto v
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn991(m, b+336, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto h
n:
	if f&4398046511104 != 0 {
		T = b + 336
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
o:
	U = x
	goto p
s:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	goto t
a:
	return
u:
	if 11 < uint32(W+-80) {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(af))))
	if X != -1 {
		ae = X
		goto x
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Y = b + 128
	r = float64(0)
	aZ = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = *(*float64)(unsafe.Add(a, uint32(Y)))
	o = Z + base.I32_trunc_sat_f64_u(bc)
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(Z+(a0-p)+-4)))
	if q < aZ {
		d = r
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < aa {
		D = aa
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	i = base.I32_wrap_i64(aw)
	if 83 <= i {
		goto y
	}
	j = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 < B {
		goto z
	}
	if q < p {
		d = r
		goto d
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(j)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto l
	}
	C = base.I32_trunc_sat_f64_s(s)
A:
	if C < 0 {
		d = r
		goto d
	}
	D = C
k:
	d = base.F64_convert_i32_u(D)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ad = base.I32_trunc_sat_f64_s(d)
B:
	ae = ad
x:
	e = base.F64_convert_i32_s(ae)
	goto b
w:
	H = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn789(m, b+336, b+176, b+160)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+336))
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ag
	if base.I32_wrap_i64(J) == 1 {
		h = ag
		goto C
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	Fn477(m, b+336, b+144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+336))
	h = bd
C:
	E = float64(0)
	if base.F64_gt(h, E)|base.F64_lt(h, E) != 1 {
		e = E
		goto b
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		t = h
		goto D
	}
	ah = float64(0)
	ai = base.F64_trunc(h)
	if base.F64_eq(ai, ah) != 0 {
		e = ah
		goto b
	}
	t = ai
D:
	aj = float64(0)
	if base.F64_le(t, aj) != 0 {
		e = aj
		goto b
	}
	ak = float64(9.007199254740991e+15)
	if base.F64_gt(t, ak) != 0 {
		e = ak
		goto b
	}
	e = t
	goto b
y:
	if !(85 <= uint32(i)) {
		j = 2
		goto e
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto e
	}
	if i == 90 {
		goto E
	}
	ab = 8
F:
	if i == 89 {
		goto G
	}
	ac = ab
H:
	j = ac
	goto e
E:
	ab = 4
	goto F
G:
	ac = 2
	goto H
l:
	a1 = Fn1747(m, s)
	a = m.M
	C = a1
	goto A
z:
	if B*j+p <= q {
		D = B
		goto k
	}
	d = r
	goto d
m:
	a2 = Fn1747(m, d)
	a = m.M
	ad = a2
	goto B
v:
	F = base.F64_add(e, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn792(m, b+288, b+112, b+96)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn510(m, b+336, b+80, b+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	Fn991(m, b+336, b+48, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto h
}
func Fn609(m *base.Module, l0 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[5]))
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
	U = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1758(m, 42, 2800)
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
	aJ = Fn1747(m, x)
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
	aK = Fn1747(m, e)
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
	Fn577(m, b+176, b+96, b+80)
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
	Fn489(m, b+176, b+64)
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
	Fn477(m, b+176, b+48)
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
	Fn489(m, b+176, b)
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
	Fn577(m, b+144, b+32, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto o
W:
	Fn1758(m, 42, 2800)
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
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, e, an, ao, H, ap, aq, I, ar, as, at, au, J, K, av, aw int64
	var ax, f, L, ay, az, aA, aB, aC, aD, aE, N, aF, aG, aH, O int64
	var aI, b, aJ, aK, P, aL, Q, R, aM, aN, aO, q, r, g, aP, aQ int32
	var S, aR, aS, k, aT, T, aU, U, aV, s, V, t, W, X, Y, aW int32
	var Z, l, aa, u, ab, aX, v, aY, aZ, a0, a1, ac, ad, a2, a3, a4 int32
	var ae, a5, n, h, o, w, x, y, af, ag, a6, a7, z, d, p, A int32
	var B, C, ah, ai, a8, a9, D, aj, ba, bb, bc, bd, be, bf int32
	var bg, bh, ak, al, bi, E, i, bj, F, bk, am, c, G, bl, bm, bn float64
	_ = aZ
	j = 0
	aI = m.G0
	b = aI - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	aJ = Fn1861(m, b+176, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	H = 4746794007244308480
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	aK = Fn1861(m, b+144, b+128)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = base.I32_wrap_i64(I)
	if I != e {
		goto n
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = bg
o:
	al = base.F64_trunc(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = al
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Q = Fn1863(m, b+96, b+80)
	a = m.M
	if Q != 2 {
		q = Q
		goto e
	}
	if K == 2 {
		goto d
	}
	if K&4294967167 != 67 {
		goto d
	}
	if base.F64_ne(al, float64(0)) != 0 {
		goto d
	}
	R = base.I32_trunc_sat_f64_u(bi)
	if R != 0 {
		goto p
	}
	q = 1
e:
	r = 1
	if base.B2i32(aK < r)&(base.B2i32(uint32(aJ) < 2)&base.B2i32(P == r))^r|base.B2i32(q == 0) != 0 {
		goto d
	}
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 72 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = aP + base.I32_trunc_sat_f64_u(E) + 12
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a5 != 0 {
		G = i
		goto f
	}
b:
	n = base.I32_trunc_sat_f64_u(E)
	if base.F64_gt(i, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_u(i)
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	w = o + n
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(x) <= uint32(h) {
		z = o
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(y) <= uint32(h) {
		z = o
		goto h
	}
	if uint32(x) < uint32(y) {
		goto s
	}
	af = y
t:
	ag = (af - h) << 3
	if ag == 0 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	base.MemoryFill(m, o+a6+h<<3, int32(0), ag)
u:
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	z = a7
h:
	*(*int32)(unsafe.Add(a, uint32(z+n))) = h
c:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 256
	return
n:
	if P != 1 {
		goto v
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
w:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+240))
	ak = bh
	goto o
v:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn477(m, b+240, b+112)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		goto w
	}
a:
	return
x:
	Fn1758(m, 42, 3272)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aj = Fn1039(m, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if aj == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+aj)+16)))
	if bc&8 != 0 {
		goto i
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(bl, float64(0)) != 0 {
		goto c
	}
	Fn1758(m, 42, 3088)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if L != 1 {
		goto y
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	bk = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = bk
j:
	if base.F64_gt(c, float64(4.294967295e+09)) != 0 {
		goto k
	}
	if base.F64_lt(c, float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		G = c
		goto f
	}
k:
	Fn1758(m, 45, 3064)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+R)))
	q = base.B2i32(aO == aM)
	goto e
q:
	aQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[76]))
	if S == aQ {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&28)+uint32(_consts[77])))
	if int32(uint32(aR)>>(uint(g)%32))&1 == 0 {
		goto b
	}
	aS = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = *(*int32)(unsafe.Add(a, uint32(k+S)))
	if aT == aS {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[78]))
	if T != 0 {
		U = T
		goto z
	}
	Fn992(m, b+240)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[78]))
	U = aU
z:
	aV = *(*int32)(unsafe.Add(a, _consts[79]))
	s = base.I32_trunc_sat_f64_u(E)
	V = 2147483647
	if uint32(s) < uint32(V) {
		goto A
	}
	t = V
B:
	W = (int32(uint32(t)>>16) ^ t) * 2146121005
	X = (aV + -1) & (int32(uint32(W)>>15) ^ g ^ W)
	Y = *(*int32)(unsafe.Add(a, uint32(k+U+X<<2)))
	if Y == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[76]))
	Z = Y
	l = aW
	aa = X
C:
	u = k + l + Z<<4
	f = *(*int64)(unsafe.Add(a, uint32(u+-8)))
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	v = l
	F = base.F64_reinterpret_i64(f)
l:
	if base.I32_trunc_sat_f64_u(F) != s {
		goto E
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	if g == aY {
		ae = u
		goto r
	}
E:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[78]))
	a1 = *(*int32)(unsafe.Add(a, _consts[79]))
	ac = (a1 + -1) & (aa + 1)
	ad = *(*int32)(unsafe.Add(a, uint32(k+a0+ac<<2)))
	if ad != 0 {
		Z = ad
		l = v
		aa = ac
		goto C
	}
	goto b
A:
	t = s
	goto B
D:
	if f&4398046511104 != 0 {
		ab = b + 240
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		aX = *(*int32)(unsafe.Add(a, _consts[76]))
		bj = *(*float64)(unsafe.Add(a, uint32(b)+240))
		v = aX
		F = bj
		goto l
	}
	v = l
	F = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto l
y:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn477(m, b+240, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if L != 7 {
		c = am
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn477(m, b+240, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = am
	goto j
g:
	if base.F64_gt(i, float64(0)) != 0 {
		goto F
	}
	d = 0
G:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	A = p + n
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) <= uint32(d) {
		D = p
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(C) <= uint32(d) {
		D = p
		goto m
	}
	if uint32(B) < uint32(C) {
		goto H
	}
	ah = C
I:
	ai = (ah - d) << 3
	if ai == 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	base.MemoryFill(m, p+a8+d<<3, int32(0), ai)
J:
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	D = a9
m:
	*(*int32)(unsafe.Add(a, uint32(D+n))) = d
	goto c
s:
	af = x
	goto t
F:
	d = -1
	goto G
H:
	ah = B
	goto I
i:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = G
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn825(m, b+240, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(bm, G) != 0 {
		goto c
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(bn, float64(0)) != 0 {
		goto x
	}
	goto c
	goto c
}
func Fn624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, aV, b, p, c, q, W, r, s, B, aW, aX, aY, X, aZ, Y int32
	var Z, k, aa, ab, ac, ad, a0, g, l, a1, a2, a3, C, a4, ae, D int32
	var t, a5, a6, af, a7, a8, a9, ba, ag, E, ah, ai, F, u, bb, bc int32
	var bd, aj, be, h, n, bf, bg, bh, G, bi, ak, H, v, bj, bk, al int32
	var bl, bm, bn, bo, w, x, I, J, am, i, y, K, bp, bq, br, an int32
	var bs, ao, ap, aq, ar, as, at, au, av, L, aw, bt, bu, ax, ay, bv int32
	var bw int32
	var bx, by, az, o, bz, aA, d, j float64
	var e, bA, N, bB, bC, aB, bD, bE, bF, bG, aC, O, bH, bI, aD, aE int64
	var P, aF, Q, aG, aH, z, aI, aJ, aK, bJ, bK, bL, aL, R, bM, bN int64
	var aM, aN, S, aO, T, aP, aQ, A, aR, aS, aT, bO, f, bP, U, bQ int64
	var bR, aU, bS, bT int64
	_, _, _, _, _, _ = a2, a7, ba, bg, bl, bo
	V = 0
	aV = m.G0
	b = aV - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = p + base.I32_trunc_sat_f64_u(bx)
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < 1 {
		ag = V
		E = V
		goto e
	}
	W = 0
	r = W
	s = W
	B = p
n:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aW) <= uint32(r) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aX) <= uint32(r) {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(B+aY)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
p:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
q:
	o = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		goto r
	}
	if base.F64_lt(o, float64(0)) != 0 {
		goto f
	}
	if base.F64_gt(o, float64(1.114111e+06)) != 0 {
		goto f
	}
	if base.F64_le(o, float64(65535)) == 0 {
		goto s
	}
	Y = s + 1
	if Y < s {
		goto t
	}
	Z = Y
u:
	k = Z
v:
	aa = r + 1
	if q != aa {
		r = aa
		s = k
		B = B + 8
		goto n
	}
	ab = k << 1
	ac = ab + 6
	if uint32(ac) < 8193 {
		ag = ab
		E = k
		goto e
	}
	ad = 67
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	l = ac
g:
	a1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a1 != 0 {
		goto w
	}
	Fn1762(m)
	a = m.M
	goto g
f:
	Fn1758(m, 45, 28888)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1758(m, 45, 28888)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = 0
	J = p + x
	if I < w {
		goto x
	}
	am = I
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	if q < 1 {
		goto z
	}
	i = I
	y = 0
	K = p
A:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bp) <= uint32(y) {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bq) <= uint32(y) {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(K+br)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
C:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
D:
	d = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_le(d, float64(65535)) == 0 {
		goto E
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	aq = base.I32_trunc_sat_f64_s(d)
G:
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(J+i<<(uint(ar)%32))+4)) = uint16(aq)
	as = i + ar
	if as < i {
		goto H
	}
	at = as
I:
	ax = at
J:
	ay = y + 1
	if q != ay {
		i = ax
		y = ay
		K = K + 8
		goto A
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
	m.G0 = b + 64
	return
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag+13)>>3))+uint32(_consts[67]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[1]))))
	F = ah * 12
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	if uint32(bb) <= uint32(u) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))) = u + ai
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = 67
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	w = E
	x = u
	goto c
h:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	Fn477(m, b+32, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
b:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	goto h
o:
	if e&4398046511104 == 0 {
		goto L
	}
	X = b + 48
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	by = *(*float64)(unsafe.Add(a, uint32(b)+48))
	N = bA
	az = by
M:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	if base.I32_wrap_i64(N) != 1 {
		goto h
	}
	goto p
L:
	N = int64(uint64(e)>>43) & 255
	az = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto M
a:
	return
s:
	k = s + 2
	goto v
t:
	Z = 2147483647
	goto u
N:
	w = k
	x = af
	goto c
O:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	bJ = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bJ) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[70]))
	ba = Fn1732(m, a9, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2]))) = t + ae
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(t)>>4)))) = uint8(ad)
	af = t
	goto i
w:
	a2 = 0
	bF = *(*int64)(unsafe.Add(a, _consts[71]))
	bG = *(*int64)(unsafe.Add(a, _consts[72]))
	aC = bF + bG
	O = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	bH = *(*int64)(unsafe.Add(a, _consts[74]))
	if bH < 51 {
		Q = O
		goto Q
	}
	bI = *(*int64)(unsafe.Add(a, _consts[75]))
	aD = bI << 1
	aE = 134217728
	if aD < aE {
		goto R
	}
	P = aE
S:
	if O < P {
		goto T
	}
	aF = O
U:
	Q = aF
Q:
	aG = 134217728
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(aH) < uint64(aG) {
		goto V
	}
	z = 0
W:
	aI = 1048576
	if uint64(aI) < uint64(z) {
		goto X
	}
	aJ = aI
Y:
	if uint64(z) < uint64(Q) {
		goto Z
	}
	aK = Q
aa:
	if aC < aK {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn1781(m, aC)
	a = m.M
ab:
	if uint32(l) < 8193 {
		goto ac
	}
	a3 = Fn1782(m, l, ad)
	a = m.M
	af = a3
	goto i
R:
	P = aD
	goto S
T:
	aF = P
	goto U
V:
	z = int64(uint64(aG-aH) >> 2)
	goto W
X:
	aJ = z
	goto Y
Z:
	aK = aJ
	goto aa
ac:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[67]))))
	a4 = Fn1780(m, C)
	a = m.M
	if a4 == 0 {
		goto O
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[1]))))
	D = C * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	if uint32(a5) <= uint32(t) {
		l = ae
		goto g
	}
	goto P
K:
	aj = 67
	be = m.G0
	h = be - 32
	m.G0 = h
	n = ai
j:
	bf = *(*int32)(unsafe.Add(a, _consts[11]))
	if bf != 0 {
		goto ad
	}
	Fn1762(m)
	a = m.M
	goto j
ae:
	w = E
	x = al
	goto c
af:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bO = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bO) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[70]))
	bo = Fn1732(m, bn, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))) = v + ak
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(v)>>4)))) = uint8(aj)
	al = v
	goto k
ad:
	bg = 0
	bK = *(*int64)(unsafe.Add(a, _consts[71]))
	bL = *(*int64)(unsafe.Add(a, _consts[72]))
	aL = bK + bL
	R = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	bM = *(*int64)(unsafe.Add(a, _consts[74]))
	if bM < 51 {
		T = R
		goto ah
	}
	bN = *(*int64)(unsafe.Add(a, _consts[75]))
	aM = bN << 1
	aN = 134217728
	if aM < aN {
		goto ai
	}
	S = aN
aj:
	if R < S {
		goto ak
	}
	aO = R
al:
	T = aO
ah:
	aP = 134217728
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(aQ) < uint64(aP) {
		goto am
	}
	A = 0
an:
	aR = 1048576
	if uint64(aR) < uint64(A) {
		goto ao
	}
	aS = aR
ap:
	if uint64(A) < uint64(T) {
		goto aq
	}
	aT = T
ar:
	if aL < aT {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn1781(m, aL)
	a = m.M
as:
	if uint32(n) < 8193 {
		goto at
	}
	bh = Fn1782(m, n, aj)
	a = m.M
	al = bh
	goto k
ai:
	S = aM
	goto aj
ak:
	aO = S
	goto al
am:
	A = int64(uint64(aP-aQ) >> 2)
	goto an
ao:
	aS = A
	goto ap
aq:
	aT = aS
	goto ar
at:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[67]))))
	bi = Fn1780(m, G)
	a = m.M
	if bi == 0 {
		goto af
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[1]))))
	H = G * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	if uint32(bj) <= uint32(v) {
		n = ak
		goto j
	}
	goto ag
x:
	am = w
	goto y
l:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn477(m, b+32, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
d:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	goto l
B:
	if f&4398046511104 == 0 {
		goto au
	}
	an = b + 48
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+48))
	U = bP
	aA = bz
av:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	if base.I32_wrap_i64(U) != 1 {
		goto l
	}
	goto C
au:
	U = int64(uint64(f)>>43) & 255
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto av
E:
	j = base.F64_add(d, float64(-65536))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto m
	}
	L = base.I32_trunc_sat_f64_s(j)
aw:
	aw = J + i<<1
	bt = L&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aw)+6)) = uint16(bt)
	bu = int32(uint32(L)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(aw)+4)) = uint16(bu)
	ax = i + 2
	goto J
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ax
	}
	ao = 2147483647
ay:
	if base.F64_ne(d, d) != 0 {
		goto az
	}
	ap = ao
aA:
	aq = ap
	goto G
ax:
	ao = -2147483648
	goto ay
az:
	ap = 0
	goto aA
H:
	at = 2147483647
	goto I
m:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aB
	}
	au = 2147483647
aC:
	if base.F64_ne(j, j) != 0 {
		goto aD
	}
	av = au
aE:
	L = av
	goto aw
aB:
	au = -2147483648
	goto aC
aD:
	av = 0
	goto aE
}
func Fn665(m *base.Module) int32 {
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
	g = *(*int32)(unsafe.Add(b, _consts[80]))
	if g != 0 {
		o = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, _consts[5]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[81])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[1]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[3])))
	if uint32(R) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[2]))) = d + j
	S = *(*int32)(unsafe.Add(b, _consts[4]))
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
	*(*int32)(unsafe.Add(b, _consts[80])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(c)
	p = 4674338390001319936
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p
	q = 4678785914535673856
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
	Fn646(m, a+512, a+320, a+304, a+288, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 4676076717884833792
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	w = 4678783715512418304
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
	Fn646(m, a+512, a+272, a+256, a+240, 10)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 4676078916908089344
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = z
	A = 4678784815024046080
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
	Fn646(m, a+512, a+224, a+208, a+192, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = D
	E = 4678788113558929408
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
	Fn646(m, a+512, a+176, a+160, a+144, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = 4675934880884850688
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	I = 4678787014047301632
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
	Fn646(m, a+512, a+128, a+112, a+96, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = 4625196817309499392
	Z = *(*int32)(unsafe.Add(b, _consts[82]))
	if Z != 0 {
		goto g
	}
	aa = Fn664(m)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	L = 4678105316838080512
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
	Fn646(m, a+512, a+80, a+64, a+48, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	N = 4674650651303608320
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	as = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = at
	au = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = au
	av = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = av
	Fn646(m, a+512, a+32, a+16, a, 2)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[80]))
	o = ae
b:
	m.G0 = a + 576
	return o
c:
	T = Fn1760(m, j, i)
	b = m.M
	c = T
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn683(m *base.Module) int32 {
	b := m.M
	var S, a, g, T, h, i, j, e, d, U, V, W, c, f, k, l int32
	var n, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o int32
	var p, q, r, s, t, ak, u, v, w, x, al, am, y, z, A, B int64
	var an, ao, C, D, E, F, ap, aq, G, H, I, J, ar, as, K, L int64
	var N, at, au, av, aw, ax, O, P, ay, az, aA, aB, Q, R, aC, aD int64
	var aE, aF int64
	S = m.G0
	a = S - 704
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[85]))
	if g != 0 {
		o = g
		goto b
	}
	T = *(*int32)(unsafe.Add(b, _consts[5]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[86])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[1]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[3])))
	if uint32(U) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[2]))) = d + j
	V = *(*int32)(unsafe.Add(b, _consts[4]))
	*(*uint8)(unsafe.Add(b, uint32(V+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = T + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977759232
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[85])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	p = 4675509369884901376
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	q = 4678882671558918144
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	ak = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = q
	Fn646(m, a+688, a+384, a+368, a+352, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = v
	w = 4678881572047290368
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	al = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	Fn646(m, a+688, a+336, a+320, a+304, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	A = 4678883771070545920
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = B
	an = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ao
	Fn646(m, a+688, a+288, a+272, a+256, 10)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 4676233948047605760
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	E = 4678880472535662592
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	ap = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	Fn646(m, a+688, a+240, a+224, a+208, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = H
	I = 4678884870582173696
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	ar = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	Fn646(m, a+688, a+192, a+176, a+160, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4625196817309499392
	ac = *(*int32)(unsafe.Add(b, _consts[87]))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = 1
	K = 4678117411465986048
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	Fn797(m, a+688, a+144)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = 4644477853214179328
	ae = Fn683(m)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(ae)
	N = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	at = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ax
	Fn498(m, a+624, a+128, a+112, a+96, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = O
	P = 4678117411465986048
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = P
	ay = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	Fn646(m, a+688, a+80, a+64, a+48, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Q = 4674637457164075008
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = R
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	aC = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aD
	aE = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aE
	aF = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aF
	Fn646(m, a+688, a+32, a+16, a, 2)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[85]))
	o = aj
b:
	m.G0 = a + 704
	return o
c:
	W = Fn1760(m, j, i)
	b = m.M
	c = W
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn699(m *base.Module, l0 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Y = Fn1863(m, b+64, b+48)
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
	ac = Fn1863(m, b+32, b+16)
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
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn489(m, b+80, b)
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
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, i, c, O, P, Q, R, S, T, p, q, U, V, W, X, r int64
	var s, Y, Z, aa, ab, t, u, v, w, ac, ad, x, y, z, A, ae int64
	var af, j, B, C, ag, ah, ai, e, aj, ak, al, am, D, E, an, ao int64
	var ap, aq, F int64
	var ar, b, k, as, at, au, av, G, H, I, l, f, aw, ax, ay, g int32
	var n, J, K, L, az, aA, aB, aC, aD, N, aE, aF, aG, aH int32
	var aI, aJ, aK, o, aL, h float64
	d = 0
	ar = m.G0
	b = ar - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == d {
		goto c
	}
	if i != 7 {
		goto f
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto c
	}
f:
	k = base.I32_wrap_i64(i)
	if uint32(k+-1) < 2 {
		goto d
	}
	if k == 195 {
		goto d
	}
	if k != 67 {
		goto g
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn896(m, b+432, b+320, b+304, b+288)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at == 6 {
		goto i
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(aJ, float64(0)) != 0 {
		goto j
	}
	Fn1758(m, 42, 41544)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1758(m, 42, 41512)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1758(m, 42, 5200)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	goto h
a:
	return
i:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	H = 7
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[1]))))
	l = G * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	if uint32(aw) <= uint32(f) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))) = f + I
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(f)>>4)))) = uint8(H)
	g = f
l:
	n = av + g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 281474976841728
	J = g + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto m
	}
	L = K
n:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(g)
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto o
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn810(m, b+512, b+224, b+208, b+192, 1512546099)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
p:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn810(m, b+512, b+176, b+160, b+144, -2091850227)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn810(m, b+512, b+128, b+112, b+96, 378559351)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 7 {
		e = j
		h = o
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		e = j
		h = o
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	C = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn795(m, b+496, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	e = ai
	h = aL
e:
	N = base.I32_wrap_i64(e)
	if N != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = h
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn808(m, b+512, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 528
	return
k:
	ay = Fn1760(m, I, H)
	a = m.M
	g = ay
	goto l
m:
	L = J
	goto n
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	Fn810(m, b+512, b+272, b+256, b+240, -1892672149)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = h
	if N&-129 == 67 {
		aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn694(m, b+496, b+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, aY, aZ, W, z, a0, a1, X, Y, A, Z, B, aa, ab, t, ac int64
	var ad, ae, a2, a3, a4, af, C, a5, a6, ag, ah, D, ai, E, aj, ak int64
	var u, al, am, an, a7, a8, a9, ba, d, ao, ap, F, bb, aq, bc, bd int64
	var ar, as int64
	var be, b, at, au, G, n, bf, e, o, bg, bh, bi, H, bj, v, I int32
	var f, bk, bl, bm, bn, bo, J, bp, bq, br, bs, av, w, K, g, bt int32
	var bu, bv, bw, bx, by, bz, h, p, bA, bB, bC, L, bD, x, N, i int32
	var bE, bF, bG, bH, bI, O, bJ, bK, bL, bM, q, aw, P, bN, r, c int32
	var s, bO, ax, y, bP, ay, az, bQ, bR, bS, aA, bT, Q, bU, bV, bW int32
	var R, bX, bY, aB, bZ, b0, b1, b2, aC, aD, b3, S, aE, b4, b5, b6 int32
	var b7, aF, aG, aH, aI, aJ, aK, aL, b8, aM, aN, aO, aP, aQ, b9, aR int32
	var aS, aT, aU, aV int32
	var j, ca, T, k, aW, U, aX, l float64
	_, _, _, _, _, _ = bh, bp, bs, bB, bJ, bM
	V = 0
	be = m.G0
	b = be - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto e
	}
	G = base.I32_trunc_sat_f64_s(j)
k:
	n = G << 2
	if uint32(n) < 8193 {
		goto l
	}
	bf = m.G0
	e = bf - 32
	m.G0 = e
	o = n
f:
	bg = *(*int32)(unsafe.Add(a, _consts[11]))
	if bg != 0 {
		goto m
	}
	Fn1762(m)
	a = m.M
	goto f
e:
	if base.F64_lt(j, float64(0)) != 0 {
		goto n
	}
	at = 2147483647
o:
	if base.F64_ne(j, j) != 0 {
		goto p
	}
	au = at
q:
	G = au
	goto k
n:
	at = -2147483648
	goto o
p:
	au = 0
	goto q
b:
	aw = 2147483647
	if uint32(q) < uint32(aw) {
		goto r
	}
	P = aw
s:
	bN = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	if n == bN {
		goto t
	}
	base.MemoryFill(m, r+P, int32(0), n)
t:
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ca)
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = P
	if c == 0 {
		goto a
	}
	bO = 0
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	if ax == bO {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(a8)
	if uint32(c) < uint32(ax) {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = int32(uint32(c) >> 5)
	az = bP + ay&134217472 + ay&224
	a9 = *(*int64)(unsafe.Add(a, uint32(az)))
	ba = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ba^-1) == 0 {
		goto v
	}
u:
	bQ = *(*int32)(unsafe.Add(a, _consts[13]))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(c)>>9)))) = uint8(bR)
v:
	if y < 1 {
		goto a
	}
	if uint32(y+-196) < 52 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(c)>>4)))))
	if aA == y&255 {
		goto a
	}
	if aA == 246 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[88]))
	Q = int32(uint32(c) >> 13)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+Q))))
	switch bU + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = r + b2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD < 1 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	T = float64(0)
	S = 0
z:
	d = *(*int64)(unsafe.Add(a, uint32(r+b3+S<<3)))
	if d == -1 {
		goto A
	}
	if 18444492273895866367 < uint64(d) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	b4 = Fn699(m, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(b4)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	aF = b7 + -1
	k = *(*float64)(unsafe.Add(a, uint32(b+128)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	aI = r + b6
	aJ = aH & aF
	aK = 2
	aL = aI + aJ<<(uint(aK)%32)
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(b8+1) < uint32(aK) {
		aR = aL
		goto F
	}
	aM = aJ
G:
	aN = 1
	aO = (aM + aN) & aF
	aP = 2
	aQ = aI + aO<<(uint(aP)%32)
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(aP) <= uint32(b9+aN) {
		aM = aO
		goto G
	}
	aR = aQ
F:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1860(m, b+128, b+16, b)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aU = base.I32_trunc_sat_f64_s(l)
H:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
A:
	aV = S + 1
	if aV != aD {
		T = base.F64_add(T, float64(1))
		S = aV
		goto z
	}
y:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 144
	return
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[67]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[1]))))
	K = av * 12
	g = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	if uint32(bt) <= uint32(g) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2]))) = g + w
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	bw = 254
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(g)>>4)))) = uint8(bw)
	if w == bu {
		q = g
		goto b
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, by+g, bx, w)
	q = g
	goto b
J:
	q = J
	goto b
K:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	a2 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a2) >> 20)
	br = *(*int32)(unsafe.Add(a, _consts[70]))
	bs = Fn1732(m, br, 33561946, e)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))) = f + v
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = -2
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(f)>>4)))) = uint8(bm)
	if v == 0 {
		J = f
		goto c
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, bo+f, bn, v)
	J = f
	goto c
m:
	bh = 0
	aY = *(*int64)(unsafe.Add(a, _consts[71]))
	aZ = *(*int64)(unsafe.Add(a, _consts[72]))
	W = aY + aZ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	a0 = *(*int64)(unsafe.Add(a, _consts[74]))
	if a0 < 51 {
		B = z
		goto M
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[75]))
	X = a1 << 1
	Y = 134217728
	if X < Y {
		goto N
	}
	A = Y
O:
	if z < A {
		goto P
	}
	Z = z
Q:
	B = Z
M:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(ab) < uint64(aa) {
		goto R
	}
	t = 0
S:
	ac = 1048576
	if uint64(ac) < uint64(t) {
		goto T
	}
	ad = ac
U:
	if uint64(t) < uint64(B) {
		goto V
	}
	ae = B
W:
	if W < ae {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn1781(m, W)
	a = m.M
X:
	if uint32(o) < 8193 {
		goto Y
	}
	bi = Fn1782(m, o, 0)
	a = m.M
	J = bi
	goto c
N:
	A = X
	goto O
P:
	Z = A
	goto Q
R:
	t = int64(uint64(aa-ab) >> 2)
	goto S
T:
	ad = t
	goto U
V:
	ae = ad
	goto W
Y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[67]))))
	bj = Fn1780(m, H)
	a = m.M
	if bj == 0 {
		goto K
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[1]))))
	I = H * 12
	f = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	bk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	if uint32(bk) <= uint32(f) {
		o = v
		goto f
	}
	goto L
I:
	bz = m.G0
	h = bz - 32
	m.G0 = h
	p = w
i:
	bA = *(*int32)(unsafe.Add(a, _consts[11]))
	if bA != 0 {
		goto Z
	}
	Fn1762(m)
	a = m.M
	goto i
aa:
	q = O
	goto b
ab:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	a7 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a7) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[70]))
	bM = Fn1732(m, bL, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))) = i + x
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	bG = -2
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(i)>>4)))) = uint8(bG)
	if x == 0 {
		O = i
		goto d
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, bI+i, bH, x)
	O = i
	goto d
Z:
	bB = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[71]))
	a4 = *(*int64)(unsafe.Add(a, _consts[72]))
	af = a3 + a4
	C = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	a5 = *(*int64)(unsafe.Add(a, _consts[74]))
	if a5 < 51 {
		E = C
		goto ad
	}
	a6 = *(*int64)(unsafe.Add(a, _consts[75]))
	ag = a6 << 1
	ah = 134217728
	if ag < ah {
		goto ae
	}
	D = ah
af:
	if C < D {
		goto ag
	}
	ai = C
ah:
	E = ai
ad:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(ak) < uint64(aj) {
		goto ai
	}
	u = 0
aj:
	al = 1048576
	if uint64(al) < uint64(u) {
		goto ak
	}
	am = al
al:
	if uint64(u) < uint64(E) {
		goto am
	}
	an = E
an:
	if af < an {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn1781(m, af)
	a = m.M
ao:
	if uint32(p) < 8193 {
		goto ap
	}
	bC = Fn1782(m, p, 0)
	a = m.M
	O = bC
	goto d
ae:
	D = ag
	goto af
ag:
	ai = D
	goto ah
ai:
	u = int64(uint64(aj-ak) >> 2)
	goto aj
ak:
	am = u
	goto al
am:
	an = am
	goto an
ap:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[67]))))
	bD = Fn1780(m, L)
	a = m.M
	if bD == 0 {
		goto ab
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[1]))))
	N = L * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if uint32(bE) <= uint32(i) {
		p = x
		goto i
	}
	goto ac
r:
	P = q
	goto s
j:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>4)))) = uint8(y)
	goto a
x:
	if c&8191 != 0 {
		goto a
	}
	goto j
w:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[89]))
	R = bW + Q*12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if bX&8 == bV {
		aB = Q
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aB = bY
aq:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	b0 = base.I32_rem_u_s(c-aB<<13, bZ)
	if b0 == 0 {
		goto j
	}
	goto a
B:
	if d&4398046511104 != 0 {
		aE = b + 128
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
C:
	return
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aG = 0
		goto ar
	}
	aW = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(U, float64(0)) != 0 {
		goto as
	}
	aX = U
at:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
ar:
	aH = aG
	goto E
as:
	aX = base.F64_add(U, aW)
	goto at
h:
	if base.F64_lt(l, float64(0)) != 0 {
		goto au
	}
	aS = 2147483647
av:
	if base.F64_ne(l, l) != 0 {
		goto aw
	}
	aT = aS
ax:
	aU = aT
	goto H
au:
	aS = -2147483648
	goto av
aw:
	aT = 0
	goto ax
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn868(m, c, l2)
	a = m.M
	if l2 != 0 {
		goto H
	}
	bH = 33731128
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
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	b = *(*int32)(unsafe.Add(a, _consts[90]))
	if l2 != 0 {
		goto L
	}
	bK = 33732000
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
	fZ = *(*float64)(unsafe.Add(a, _consts[91]))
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
	eR = *(*int32)(unsafe.Add(a, _consts[90]))
	b2 = (eR + 1) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[92]))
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
	eT = Fn1760(m, e, 0)
	a = m.M
	y = eT
d:
	b5 = 2147483647
	if uint32(y) < uint32(b5) {
		goto ag
	}
	aN = b5
ah:
	d6 = *(*float64)(unsafe.Add(a, _consts[91]))
	if base.F64_eq(d6, float64(0)) != 0 {
		goto k
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[90]))
	b6 = e2 << 3
	if b6 == e1 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, b7+aN, b7+base.I32_trunc_sat_f64_u(d6), b6)
k:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[91])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[92])) = e
aa:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(c))) = et
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[90]))
	d7 = *(*float64)(unsafe.Add(a, _consts[91]))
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
	e7 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = e7 + 1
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
	e8 = *(*int32)(unsafe.Add(a, _consts[90]))
	cg = e8
N:
	ch = 3
	ci = l0 << (uint(ch) % 32)
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[90]))
	cj = (fa + l1) << (uint(ch) % 32)
	aQ = *(*int32)(unsafe.Add(a, _consts[92]))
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
	fc = Fn1760(m, f, 0)
	a = m.M
	z = fc
e:
	cm = 2147483647
	if uint32(z) < uint32(cm) {
		goto au
	}
	aS = cm
av:
	d8 = *(*float64)(unsafe.Add(a, _consts[91]))
	if base.F64_eq(d8, float64(0)) != 0 {
		goto m
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[90]))
	cn = fl << 3
	if cn == fk {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, co+aS, co+base.I32_trunc_sat_f64_u(d8), cn)
m:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	fm = 0
	*(*float64)(unsafe.Add(a, _consts[91])) = base.F64_convert_i32_u(aS)
	*(*int32)(unsafe.Add(a, _consts[92])) = f
ao:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(c))) = eu
	cp = l1 << 3
	if cp == 0 {
		goto aw
	}
	fn = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[91]))
	cq = d + base.I32_trunc_sat_f64_u(f1)
	fo = *(*int32)(unsafe.Add(a, _consts[90]))
	base.MemoryCopy(m, cq+fo<<3, cq+ci, cp)
aw:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = fq + l1
	aT = l1 - b + cg
	cr = aT + b
	if aT < 2 {
		goto ax
	}
	fr = 0
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	f2 = *(*float64)(unsafe.Add(a, _consts[91]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	f3 = *(*float64)(unsafe.Add(a, _consts[91]))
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
	*(*int32)(unsafe.Add(a, _consts[90])) = a1
	ad = a1 - b
	cX = *(*int32)(unsafe.Add(a, _consts[90]))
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
	f4 = *(*float64)(unsafe.Add(a, _consts[91]))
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
	fB = *(*int32)(unsafe.Add(a, _consts[90]))
	dg = (fB + 1) << 3
	bc = *(*int32)(unsafe.Add(a, _consts[92]))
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
	fD = Fn1760(m, g, 0)
	a = m.M
	C = fD
g:
	dj = 2147483647
	if uint32(C) < uint32(dj) {
		goto a3
	}
	be = dj
a4:
	ec = *(*float64)(unsafe.Add(a, _consts[91]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto t
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[90]))
	dk = fM << 3
	if dk == fL {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, dl+be, dl+base.I32_trunc_sat_f64_u(ec), dk)
t:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	fN = 0
	*(*float64)(unsafe.Add(a, _consts[91])) = base.F64_convert_i32_u(be)
	*(*int32)(unsafe.Add(a, _consts[92])) = g
aX:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(c))) = eK
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[90]))
	ed = *(*float64)(unsafe.Add(a, _consts[91]))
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
	fR = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = fR + 1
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
	fS = *(*int32)(unsafe.Add(a, _consts[90]))
	dt = fS
aK:
	du = dt - cX
	ao = du + ad
	dv = ao << 3
	if dv == 0 {
		goto bb
	}
	f6 = *(*float64)(unsafe.Add(a, _consts[91]))
	dw = d + base.I32_trunc_sat_f64_u(f6)
	base.MemoryCopy(m, dw+ci, dw+b<<3, dv)
bb:
	*(*int32)(unsafe.Add(a, _consts[90])) = ad + l0 + du
	dx = ao + l0
	if ao < 2 {
		goto bc
	}
	fT = 0
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	f7 = *(*float64)(unsafe.Add(a, _consts[91]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	f8 = *(*float64)(unsafe.Add(a, _consts[91]))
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
	*(*int32)(unsafe.Add(a, _consts[90])) = bo
	m.G0 = c + 16
	return bo - l0
H:
	bH = 33731144
	goto I
J:
	az = bI
	goto K
L:
	bK = 33732004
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
	f0 = *(*float64)(unsafe.Add(a, _consts[91]))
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
	eS = Fn1747(m, G)
	a = m.M
	b3 = eS
	goto ad
ab:
	G = base.F64_convert_i32_s(aL)
	goto ac
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[67]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[1]))))
	aM = b4 * 12
	k = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	if uint32(eU) <= uint32(k) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2]))) = k + X
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[4]))
	eX = 254
	*(*uint8)(unsafe.Add(a, uint32(eW+int32(uint32(k)>>4)))) = uint8(eX)
	if X == eV {
		y = k
		goto d
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, eZ+k, eY, X)
	y = k
	goto d
bL:
	e0 = Fn1760(m, X, 0)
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
	fb = Fn1747(m, H)
	a = m.M
	ck = fb
	goto ar
ap:
	H = base.F64_convert_i32_s(aQ)
	goto aq
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[67]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[1]))))
	aR = cl * 12
	l = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	if uint32(fd) <= uint32(l) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2]))) = l + Y
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[4]))
	fg = 254
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(l)>>4)))) = uint8(fg)
	if Y == fe {
		z = l
		goto e
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, fi+l, fh, Y)
	z = l
	goto e
bM:
	fj = Fn1760(m, Y, 0)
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
	f5 = *(*float64)(unsafe.Add(a, _consts[91]))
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
	fC = Fn1747(m, K)
	a = m.M
	dh = fC
	goto a0
aY:
	K = base.F64_convert_i32_s(bc)
	goto aZ
a2:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[67]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[1]))))
	bd = di * 12
	q = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	fE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	if uint32(fE) <= uint32(q) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2]))) = q + an
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[4]))
	fH = 254
	*(*uint8)(unsafe.Add(a, uint32(fG+int32(uint32(q)>>4)))) = uint8(fH)
	if an == fF {
		C = q
		goto g
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, fJ+q, fI, an)
	C = q
	goto g
cb:
	fK = Fn1760(m, an, 0)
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
func Fn765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, ar, b, c, C, e, as, t, D, E, o, F, G, H, I, at int32
	var au, u, J, p, K, d, v, L, j, N, O, P, Q, av, R, aw int32
	var S, k, T, U, V, W, ax, X, ay, w, Y, Z, aa, ab, az, aA int32
	var ac, x, ad, y, ae, af, z, ag, aB, aC, aD, aE, q, aF int32
	var r, aG, f, aH, aI, aJ, aK, aL, ah, ai, aM, A, aN, aO, aP, l float64
	var aj, ak, al, B, aQ, am, g, h float64
	var an, ao, ap, n, s, aR, i int64
	_ = aq
	aq = 0
	ar = m.G0
	b = ar - 32
	m.G0 = b
	r = float64(1)
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	C = c + l1*24
	aG = *(*float64)(unsafe.Add(a, _consts[94]))
	e = C + base.I32_trunc_sat_f64_u(aG)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch as + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		h = r
		i = 2
	case 4:
		goto l
	case 5, 8:
		goto m
	case 7:
		goto n
	case 9:
		goto o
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
e:
	g = float64(0)
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn765(m, b+16, aB)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+16))
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = l
	if 1 < uint64(n+-1) {
		goto p
	}
	aj = float64(0)
	if base.F64_gt(l, aj)|base.F64_lt(l, aj) != 1 {
		goto c
	}
	h = l
	i = n
	goto b
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af == -1 {
		g = r
		goto a
	}
	z = af
q:
	Fn765(m, b+16, z)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(aO, float64(0)) != 0 {
		goto e
	}
	aP = *(*float64)(unsafe.Add(a, _consts[94]))
	ag = *(*int32)(unsafe.Add(a, uint32(c+z*24+base.I32_trunc_sat_f64_u(aP))+16))
	if ag != -1 {
		z = ag
		goto q
	}
	g = r
	goto a
n:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad == -1 {
		goto e
	}
	y = ad
	ai = float64(0)
r:
	Fn765(m, b+16, y)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(aM, float64(0)) != 0 {
		goto s
	}
	A = ai
t:
	aN = *(*float64)(unsafe.Add(a, _consts[94]))
	ae = *(*int32)(unsafe.Add(a, uint32(c+y*24+base.I32_trunc_sat_f64_u(aN))+16))
	if ae != -1 {
		y = ae
		ai = A
		goto r
	}
	g = A
	goto a
l:
	ap = 2
	*(*int64)(unsafe.Add(a, _consts[95])) = ap
	*(*int64)(unsafe.Add(a, _consts[96])) = 4607182418800017408
	h = r
	i = ap
	goto b
k:
	ao = 2
	*(*int64)(unsafe.Add(a, _consts[95])) = ao
	*(*int64)(unsafe.Add(a, _consts[96])) = 4607182418800017408
	h = float64(0)
	i = ao
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u < 1 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = J
u:
	aI = *(*float64)(unsafe.Add(a, _consts[91]))
	K = c + base.I32_trunc_sat_f64_u(aI) + p<<3
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	if d < 256 {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[97])) = 2
	*(*int64)(unsafe.Add(a, _consts[98])) = 4607182418800017408
f:
	if u != 0 {
		goto w
	}
	ah = float64(1)
x:
	g = ah
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t < 65536 {
		goto y
	}
	f = base.F64_convert_i32_u(int32(uint32(t+-65536)>>10) + 55296)
z:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto g
	}
	o = base.I32_trunc_sat_f64_s(f)
A:
	if o < 256 {
		goto B
	}
	an = 2
	*(*int64)(unsafe.Add(a, _consts[97])) = an
	*(*int64)(unsafe.Add(a, _consts[98])) = 4607182418800017408
	h = float64(0)
	i = an
	goto b
y:
	f = base.F64_convert_i32_s(t)
	goto z
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto C
	}
	D = 2147483647
D:
	if base.F64_ne(f, f) != 0 {
		goto E
	}
	E = D
F:
	o = E
	goto A
C:
	D = -2147483648
	goto D
E:
	E = 0
	goto F
B:
	aH = *(*float64)(unsafe.Add(a, _consts[99]))
	F = o>>3 + base.I32_trunc_sat_f64_u(aH)
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto G
	}
	H = G
H:
	I = c + H
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	au = int32(int64(at) | int64(int32(1)<<(uint(o&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(au)
	g = float64(0)
	goto a
G:
	H = F
	goto H
v:
	v = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = 255
	if v < L {
		goto I
	}
	j = L
J:
	if v < 256 {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[97])) = 2
	*(*int64)(unsafe.Add(a, _consts[98])) = 4607182418800017408
K:
	if j < d {
		goto h
	}
	if (j+d)&1 != 0 {
		S = d
		goto L
	}
	aJ = *(*float64)(unsafe.Add(a, _consts[99]))
	N = d>>3 + base.I32_trunc_sat_f64_u(aJ)
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto M
	}
	P = O
N:
	Q = c + P
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = 1
	aw = int32(int64(av) | int64(R<<(uint(d&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aw)
	S = d + R
L:
	if j == d {
		goto h
	}
	k = S
O:
	aK = *(*float64)(unsafe.Add(a, _consts[99]))
	T = k>>3 + base.I32_trunc_sat_f64_u(aK)
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto P
	}
	V = U
Q:
	W = c + V
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = 1
	ay = int32(int64(ax) | int64(X<<(uint(k&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ay)
	w = k + X
	aL = *(*float64)(unsafe.Add(a, _consts[99]))
	Y = w>>3 + base.I32_trunc_sat_f64_u(aL)
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto R
	}
	aa = Z
S:
	ab = c + aa
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aA = int32(int64(az) | int64(int32(1)<<(uint(w&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aA)
	if w < j {
		k = k + 2
		goto O
	}
h:
	ac = p + 1
	if ac < p {
		goto T
	}
	x = ac
U:
	if x < u+J {
		p = x
		goto u
	}
	goto f
I:
	j = v
	goto J
M:
	P = N
	goto N
P:
	V = T
	goto Q
R:
	aa = Y
	goto S
T:
	x = 2147483647
	goto U
w:
	ah = float64(0)
	goto x
s:
	A = float64(1)
	goto t
c:
	aQ = *(*float64)(unsafe.Add(a, _consts[94]))
	aF = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aQ))+4))
	if aF != 0 {
		goto V
	}
	am = float64(1)
W:
	g = am
	goto a
p:
	if n == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	aR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	if s != 1 {
		goto X
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)))
	al = float64(0)
	q = base.F64_gt(ak, al) | base.F64_lt(ak, al)
d:
	if q != 0 {
		h = l
		i = n
		goto b
	}
	goto c
X:
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	if s&-129 == 67 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[5]))
		aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(B))))
		q = base.B2i32(aE != aC)
		goto d
	}
	if s == 4 {
		q = base.F64_ne(B, float64(0))
		goto d
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(B) != 0)
	goto d
V:
	am = float64(0)
	goto W
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, e, l, d, u, T, U, V, W, v, X, Y, w, Z, n int32
	var aa, ab, ac, f, ad, ae, af, ag, ah, ai, aj, o, g, x, p, ak int32
	var y, z, A, al, am, B, an, ao, ap, aq, ar, as int32
	var h, C, D, E, at, au, av, aw, ax, ay, az, i, aA, F, aB, G int64
	var aC, aD, H, aE, aF, q, aG, aH, c, aI, aJ, I, aK, J, aL, r int64
	var aM, aN, aO, aP, aQ, aR int64
	var aS, K, aT, aU, s, aV, L, N, O, P, Q, t, aW, j, k, aX float64
	var aY, R float64
	S = m.G0
	b = S - 192
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto f
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aS)
	if h != 7 {
		goto l
	}
	if e == 0 {
		goto f
	}
l:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = base.I32_wrap_i64(C)
	if l < 6 {
		goto g
	}
	if l&-129 == 67 {
		goto g
	}
	d = base.I32_wrap_i64(h)
	if d&-129 == 67 {
		goto b
	}
	if d < 6 {
		goto b
	}
	D = h & 4294967295
	if base.B2i32(D == 7)&base.B2i32(e == 0) != 0 {
		goto b
	}
	if d == 33 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	u = base.I32_wrap_i64(E)
	if u == 7 {
		goto h
	}
	if u != 33 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn799(m, b+160, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = aw
	s = aT
n:
	if base.I32_wrap_i64(i) == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = s
	F = i
	L = s
o:
	if l != base.I32_wrap_i64(F) {
		goto p
	}
	if base.I32_trunc_sat_f64_u(K) == base.I32_trunc_sat_f64_u(L) {
		goto b
	}
p:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	w = base.I32_wrap_i64(G)
	if w == 7 {
		goto j
	}
	if w != 33 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn501(m, b+176, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(H+-1) {
		goto r
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	O = float64(0)
	j = base.F64_convert_i32_u(base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1)
d:
	if base.F64_ne(j, float64(0)) != 0 {
		goto s
	}
t:
	ah = Fn663(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if D != 7 {
		goto u
	}
	if ah == e {
		goto v
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	c = C
	k = K
w:
	o = base.I32_trunc_sat_f64_u(k)
	if c != 7 {
		goto x
	}
	if o == 0 {
		goto c
	}
x:
	if c != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = k
	p = 1
z:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn797(m, b+176, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	if base.I32_wrap_i64(I) == 7 {
		goto A
	}
	B = p
B:
	Fn714(m, b+128, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+128))
	r = aL
	R = aY
C:
	if r != 0 {
		c = r
		k = R
		goto w
	}
c:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn816(m, b+176, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	m.G0 = b + 192
	return
f:
	Fn1758(m, 42, 3408)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1758(m, 42, 3448)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1758(m, 42, 3496)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1758(m, 42, 3552)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn714(m, b+144, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+144))
	F = aA
	L = aV
	goto o
h:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = W + base.I32_trunc_sat_f64_u(aU)
	az = int64(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = az
	s = base.F64_convert_i32_s(X)
	goto n
m:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn797(m, b+176, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if V != 7 {
		goto i
	}
	goto h
a:
	return
j:
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+160))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(aW))+4)))
	j = base.F64_convert_i32_u(ag & 1)
	goto d
q:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn797(m, b+160, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ae != 7 {
		goto t
	}
	goto j
r:
	if base.B2i32(H == 0) != 0 {
		j = base.F64_convert_i32_u(int32(1))
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	n = b + 64
	q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if q != 1 {
		goto D
	}
	P = *(*float64)(unsafe.Add(a, uint32(n)))
	Q = float64(0)
	f = base.F64_gt(P, Q) | base.F64_lt(P, Q)
e:
	j = base.F64_convert_i32_u(base.B2i32(f == 0))
	goto d
D:
	t = *(*float64)(unsafe.Add(a, uint32(n)))
	if q&-129 == 67 {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[5]))
		ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(t))))
		f = base.B2i32(ac != aa)
		goto e
	}
	if q == 4 {
		f = base.F64_ne(t, float64(0))
		goto e
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto e
E:
	Fn1758(m, 42, 3600)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = aj + y
	J = int64(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if J == 0 {
		B = z
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(A)+8))
	r = J
	R = base.F64_convert_i32_s(al)
	goto C
y:
	g = base.I32_wrap_i64(c)
	if g != d {
		goto F
	}
	if o == e {
		goto E
	}
F:
	if g == 33 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = k
	x = 7
	if g == x {
		y = o
		z = x
		goto k
	}
	p = g
	goto z
A:
	aX = *(*float64)(unsafe.Add(a, uint32(b)+160))
	y = base.I32_trunc_sat_f64_u(aX)
	z = p
	goto k
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, n, o, R, S, T, U, p, q, r, V, W, X, Y, f, s int64
	var Z, aa, ab, t, ac, ad, u, v, w, ae, af, ag, ah, ai, g, x int64
	var aj, ak, al, y, am, an, ao, ap int64
	var aq, b, z, A, ar, as, at, B, C, D, au, av, aw, E, F, G int32
	var H, k, d, ax, e, ay, I, i, az, aA, aB, J, aC, K, aD, L int32
	var j, aE, aF, aG, N, aH, O, l, aI int32
	var aJ, aK, aL, aM, P, h, aN, Q float64
	_ = ay
	c = 0
	aq = m.G0
	b = aq - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	z = Fn1863(m, b+192, b+176)
	a = m.M
	if z != 2 {
		B = z
		goto k
	}
	if o == 2 {
		goto a
	}
	if o&4294967167 != 67 {
		goto a
	}
	A = base.I32_trunc_sat_f64_u(aJ)
	if A == 0 {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	at = *(*int32)(unsafe.Add(a, uint32(as+A)))
	B = base.B2i32(at == ar)
k:
	if B == 0 {
		goto a
	}
l:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 336
	return
a:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	C = Fn1863(m, b+160, b+144)
	a = m.M
	if C != 2 {
		E = C
		goto m
	}
	if r == 2 {
		goto b
	}
	if r&4294967167 != 67 {
		goto b
	}
	D = base.I32_trunc_sat_f64_u(aK)
	if D == 0 {
		goto n
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+D)))
	E = base.B2i32(aw == au)
m:
	if E == 0 {
		goto b
	}
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = base.I32_trunc_sat_f64_u(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	G = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(aM)
	P = base.F64_convert_i32_u(H)
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	d = k + F
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == G {
		goto o
	}
	e = G
	h = float64(0)
p:
	ay = base.B2i32(-1 < e)
	if -1 < e {
		i = e
		goto q
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto r
	}
	I = 0
s:
	i = I
q:
	if 2147483646 < uint32(i) {
		goto i
	}
	if base.F64_ne(h, base.F64_convert_i32_u(i)) != 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(i) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(i) {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+aB+i<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
u:
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	K = Fn1863(m, b+96, b+80)
	a = m.M
	if K == 2 {
		goto v
	}
	if K != 0 {
		goto w
	}
v:
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn1066(m, b+224, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aN, float64(0)) != 0 {
		goto x
	}
w:
	if -1 < e {
		j = e
		goto y
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto z
	}
	L = 0
A:
	j = L
y:
	if 2147483646 < uint32(j) {
		goto j
	}
	if base.F64_ne(h, base.F64_convert_i32_u(j)) != 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aE) <= uint32(j) {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aF) <= uint32(j) {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+aG+j<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
C:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn1842(m, b+320, H, b)
	a = m.M
x:
	O = e + 1
	if O < e {
		goto D
	}
	l = O
E:
	Q = base.F64_convert_i32_s(l)
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(Q, base.F64_convert_i32_u(aI)) != 0 {
		e = l
		h = Q
		goto p
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	goto h
r:
	I = -1
	goto s
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	goto d
i:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn789(m, b+272, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	goto u
t:
	if f&4398046511104 != 0 {
		J = b + 320
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
e:
	return
z:
	L = -1
	goto A
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	goto g
j:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = h
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn789(m, b+256, b+32, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	goto C
B:
	if g&4398046511104 != 0 {
		N = b + 320
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
D:
	l = 2147483647
	goto E
}
func Fn911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1696(m, b+256, b+96, b+80, b+64, b+48, b+32)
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
	aJ = Fn912(m, b+16, b, c+1)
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
	Fn1758(m, 42, 36536)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1758(m, 42, 36592)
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
	Fn789(m, b+240, b+160, b+144)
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
	Fn789(m, b+224, b+128, b+112)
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
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, k, aa, ab, z, ac, ad, A, l, ae, af, B, ag, ah, C int32
	var ai, aj, ak, al, am, an, ao, ap int32
	var n, aq, ar, as, at, o, au, av, aw, ax, p, ay, az, aA, aB, q int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var r, aO, aP, D, E, F, s, aQ, aR, G, H, I, t, aS, aT, J float64
	var K, L, u, aU, aV, N, O, P, aW, aX, c, v, Q, R, g, aY float64
	var aZ, d, w, S, T, h, a0, a1, e, x, U, V, i, a2, a3, f float64
	var y, W, X, j, Y float64
	Z = m.G0
	b = Z - 240
	m.G0 = b
	k = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != k {
		z = k
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	if n != 1 {
		goto g
	}
	D = r
	E = r
h:
	F = base.F64_sub(E, D)
	z = base.F64_ne(F, F)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		A = k
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	if o != 1 {
		goto j
	}
	G = s
	H = s
k:
	I = base.F64_sub(H, G)
	A = base.F64_ne(I, I)
i:
	l = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != l {
		B = l
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	if p != 1 {
		goto m
	}
	J = t
	K = t
n:
	L = base.F64_sub(K, J)
	B = base.F64_ne(L, L)
l:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 1 {
		C = l
		goto o
	}
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	if q != 1 {
		goto p
	}
	N = u
	O = u
q:
	P = base.F64_sub(O, N)
	C = base.F64_ne(P, P)
o:
	if A|z|B|C != 0 {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 1 {
		goto s
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aW
t:
	v = float64(0)
	if base.F64_gt(c, v)|base.F64_lt(c, v) != 1 {
		g = v
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	g = c
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak != 1 {
		goto v
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aY
w:
	w = float64(0)
	if base.F64_gt(d, w)|base.F64_lt(d, w) != 1 {
		h = w
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	h = d
c:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto y
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = a0
z:
	x = float64(0)
	if base.F64_gt(e, x)|base.F64_lt(e, x) != 1 {
		i = x
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	i = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ao != 1 {
		goto B
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = a2
C:
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) != 1 {
		j = y
		goto e
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	j = f
e:
	Y = base.F64_add(base.F64_add(base.F64_mul(i, float64(1000)), base.F64_add(base.F64_mul(h, float64(60000)), base.F64_mul(g, float64(3.6e+06)))), j)
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 240
	return
g:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn489(m, b+224, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn489(m, b+208, b+160)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		aP = *(*float64)(unsafe.Add(a, uint32(b)+208))
		D = aP
		E = aO
		goto h
	}
a:
	return
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn489(m, b+224, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn489(m, b+208, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+208))
	G = aR
	H = aQ
	goto k
m:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn489(m, b+224, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn489(m, b+208, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+208))
	J = aT
	K = aS
	goto n
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn489(m, b+224, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn489(m, b+208, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+208))
	N = aV
	O = aU
	goto q
s:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn477(m, b+224, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = aX
	goto t
u:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
v:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn477(m, b+224, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = aZ
	goto w
x:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
y:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn477(m, b+224, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = a1
	goto z
A:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		i = U
		goto d
	}
	i = V
	goto d
B:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn477(m, b+224, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = a3
	goto C
D:
	W = float64(0)
	X = base.F64_trunc(f)
	if base.F64_eq(X, W) != 0 {
		j = W
		goto e
	}
	j = X
	goto e
}
func Fn979(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var b, N, c, p, q, O, P, j, k, Q, r, R, S, T, s, aE int64
	var t, U int64
	var V, W, u, v, X, l, w, Y, h, Z, aa, x, f, y, aF, n int32
	var ab, aG, ac int32
	var z, ad, A, ae, B, af, ag, aH, aI, ah, ai, aj, C, ak, al, am float64
	var an, aJ, aK, ao, ap, d, D, E, aq, aL, aM, F, aN, aO, aP, aQ float64
	var aR, aS, ar, G, H, I, as, aT, aU, aV, at, au, av, aW, aX, i float64
	var J, aY, aZ, a0, a1, a2, K, aw, L, ax, g, o, ay, az, aA, aB float64
	var aC, aD, e float64
	_, _ = aF, aG
	b = base.I64_reinterpret_f64(l1)
	N = 52
	V = base.I32_wrap_i64(int64(uint64(b)>>(uint(N)%64))) & 2047
	W = V + -1086
	c = base.I64_reinterpret_f64(l0)
	u = base.I32_wrap_i64(int64(uint64(c) >> (uint(N) % 64)))
	if uint32(u+-2047) < 4294965250 {
		goto g
	}
	if 4294967167 < uint32(W) {
		k = c
		f = 0
		goto b
	}
g:
	p = b << 1
	if uint64(p+-1) < 18437736874454810623 {
		goto h
	}
	z = float64(1)
	if c == 4607182418800017408 {
		e = z
		goto a
	}
	if p == 0 {
		e = z
		goto a
	}
	q = c << 1
	if 18437736874454810624 < uint64(q) {
		goto i
	}
	if uint64(p) < 18437736874454810625 {
		goto j
	}
i:
	return base.F64_add(l0, l1)
a:
	return e
b:
	Q = -134217728
	ah = base.F64_reinterpret_i64(b & Q)
	r = k + -4604531861337669632
	R = k - r&-4503599627370496
	ai = base.F64_reinterpret_i64((R + 2147483648) & -4294967296)
	y = base.I32_wrap_i64(int64(uint64(r)>>45)) & 127 << 5
	aj = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	C = base.F64_add(base.F64_mul(ai, aj), float64(-1))
	aF = 0
	ak = *(*float64)(unsafe.Add(a, _consts[101]))
	al = base.F64_mul(C, ak)
	am = base.F64_mul(C, al)
	S = 52
	an = base.F64_convert_i64_s(r >> (uint(S) % 64))
	aJ = *(*float64)(unsafe.Add(a, _consts[102]))
	aK = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	ao = base.F64_add(base.F64_mul(an, aJ), aK)
	ap = base.F64_mul(aj, base.F64_sub(base.F64_reinterpret_i64(R), ai))
	d = base.F64_add(C, ap)
	D = base.F64_add(ao, d)
	E = base.F64_add(am, D)
	aq = base.F64_mul(ak, d)
	aL = *(*float64)(unsafe.Add(a, _consts[104]))
	aM = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	F = base.F64_mul(d, aq)
	aN = *(*float64)(unsafe.Add(a, _consts[106]))
	aO = *(*float64)(unsafe.Add(a, _consts[107]))
	aP = *(*float64)(unsafe.Add(a, _consts[108]))
	aQ = *(*float64)(unsafe.Add(a, _consts[109]))
	aR = *(*float64)(unsafe.Add(a, _consts[110]))
	aS = *(*float64)(unsafe.Add(a, _consts[111]))
	ar = base.F64_add(base.F64_add(base.F64_add(am, base.F64_sub(D, E)), base.F64_add(base.F64_mul(ap, base.F64_add(al, aq)), base.F64_add(base.F64_add(base.F64_mul(an, aL), aM), base.F64_add(d, base.F64_sub(ao, D))))), base.F64_mul(base.F64_mul(d, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(d, aN), aO)), base.F64_add(base.F64_mul(d, aP), aQ))), base.F64_add(base.F64_mul(d, aR), aS))))
	G = base.F64_add(E, ar)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & Q)
	I = base.F64_mul(ah, H)
	T = base.I64_reinterpret_f64(I)
	n = base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))) & 2047
	if uint32(n+-969) < 63 {
		ab = n
		goto e
	}
	if 968 < uint32(n) {
		goto k
	}
	if f != 0 {
		goto l
	}
	as = float64(1)
m:
	return as
h:
	if uint64(c<<1+-1) < 18437736874454810623 {
		goto n
	}
	A = base.F64_mul(l0, l0)
	if -1 < c {
		B = A
		goto o
	}
	v = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(v) < 1023 {
		l = 0
		goto c
	}
	if 1075 < uint32(v) {
		l = 2
		goto c
	}
	O = int64(1) << (uint(base.I64_extend_i32_u(1075-v)) % 64)
	if (O+-1)&b != 0 {
		l = 0
		goto c
	}
	if O&b == 0 {
		goto p
	}
	X = 1
q:
	l = X
c:
	if l == 1 {
		goto r
	}
	ae = A
s:
	B = ae
o:
	if -1 < b {
		e = B
		goto a
	}
	return base.F64_div(float64(1), B)
j:
	if q == 9214364837600034816 {
		e = z
		goto a
	}
	if base.B2i32(uint64(q) < 9214364837600034816)^base.B2i32(b < 0) != 0 {
		goto t
	}
	ad = base.F64_mul(l1, l1)
u:
	return ad
t:
	ad = float64(0)
	goto u
n:
	if -1 < c {
		j = c
		aa = u
		x = 0
		goto f
	}
	w = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(w) < 1023 {
		h = 0
		goto d
	}
	if 1075 < uint32(w) {
		h = 2
		goto d
	}
	P = int64(1) << (uint(base.I64_extend_i32_u(1075-w)) % 64)
	if (P+-1)&b != 0 {
		h = 0
		goto d
	}
	if P&b == 0 {
		goto v
	}
	Y = 1
w:
	h = Y
d:
	if h != 0 {
		goto x
	}
	af = base.F64_sub(l0, l0)
	return base.F64_div(af, af)
p:
	X = 2
	goto q
r:
	ae = base.F64_neg(A)
	goto s
f:
	if 4294967167 < uint32(W) {
		goto y
	}
	ag = float64(1)
	if j == 4607182418800017408 {
		e = ag
		goto a
	}
	if uint32(V) < 958 {
		e = ag
		goto a
	}
	if base.B2i32(b < 0) == base.B2i32(4607182418800017408 < uint64(j)) {
		goto z
	}
	aH = Fn976(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return aH
x:
	if h == 1 {
		goto A
	}
	Z = 0
B:
	j = base.I64_reinterpret_f64(l0) & 9223372036854775807
	aa = u & 2047
	x = Z
	goto f
v:
	Y = 2
	goto w
A:
	Z = 262144
	goto B
y:
	if aa != 0 {
		k = j
		f = x
		goto b
	}
	k = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 + -234187180623265792
	f = x
	goto b
z:
	aI = Fn976(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return aI
e:
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[112]))
	at = *(*float64)(unsafe.Add(a, _consts[113]))
	au = base.F64_add(base.F64_mul(I, aV), at)
	av = base.F64_sub(au, at)
	aW = *(*float64)(unsafe.Add(a, _consts[114]))
	aX = *(*float64)(unsafe.Add(a, _consts[115]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ah), H), base.F64_mul(l1, base.F64_add(base.F64_add(ar, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(av, aW), base.F64_add(base.F64_mul(av, aX), I)))
	J = base.F64_mul(i, i)
	aY = *(*float64)(unsafe.Add(a, _consts[116]))
	aZ = *(*float64)(unsafe.Add(a, _consts[117]))
	a0 = *(*float64)(unsafe.Add(a, _consts[118]))
	a1 = *(*float64)(unsafe.Add(a, _consts[119]))
	s = base.I64_reinterpret_f64(au)
	ac = base.I32_wrap_i64(s) << 4 & 2032
	a2 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[120])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, aY), aZ)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a0), a1)), base.F64_add(a2, i)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[121])))
	t = aE + (s+base.I64_extend_i32_u(f))<<45
	if ab != 0 {
		goto C
	}
	if s&2147483648 != 0 {
		goto D
	}
	aw = base.F64_reinterpret_i64(t + -4544132024016830464)
	aC = base.F64_mul(base.F64_add(base.F64_mul(aw, K), aw), float64(5.486124068793689e+303))
E:
	return aC
k:
	if uint32(n) < 1033 {
		ab = 0
		goto e
	}
	if -1 < T {
		goto F
	}
	aT = Fn976(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aT
l:
	as = float64(-1)
	goto m
F:
	aU = Fn976(m, f, float64(3.105036184601418e+231))
	a = m.M
	return aU
C:
	aD = base.F64_reinterpret_i64(t)
	e = base.F64_add(base.F64_mul(aD, K), aD)
	goto a
D:
	U = t + 4602678819172646912
	L = base.F64_reinterpret_i64(U)
	ax = base.F64_mul(L, K)
	g = base.F64_add(ax, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) == 0 {
		aB = g
		goto G
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	o = float64(1)
I:
	ay = base.F64_add(g, o)
	az = base.F64_sub(base.F64_add(ay, base.F64_add(base.F64_add(ax, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(o, ay)))), o)
	if base.F64_eq(az, float64(0)) != 0 {
		goto J
	}
	aA = az
K:
	aB = aA
G:
	aC = base.F64_mul(aB, float64(2.2250738585072014e-308))
	goto E
H:
	o = float64(-1)
	goto I
J:
	aA = base.F64_reinterpret_i64(U & int64(-9223372036854775807-1))
	goto K
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, j, c, k, l, Q, R, S, v, T, U, n, o, V, W int32
	var X, w, Y, Z, aa, p, ab, ac, ad, q, ae, af int32
	var x, r, ag, f, y, s, ah, g, z, A float64
	var t, d, B, C, ai, aj, D, E, ak, al, am, h, u, e, F, G int64
	var an, ao, H, I, ap, aq, ar, i, J, K, as, at, au, av, aw, ax int64
	var L, N, ay, az, aA, aB, aC, aD, O int64
	P = m.G0
	b = P - 384
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	c = j + l1
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = x
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(k)
	switch k + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	default:
	}
	if k == 195 {
		goto d
	}
j:
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn789(m, b+352, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+352))
	f = ag
	h = am
b:
	if base.I32_wrap_i64(h) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(n)
	switch n + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	default:
	}
	if n == 195 {
		goto g
	}
l:
	F = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn789(m, b+352, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = ah
	i = ar
c:
	if base.I32_wrap_i64(i) != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(p)
	if p == 72 {
		goto n
	}
	if p == 0 {
		goto o
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn794(m, b+352, b+96, b+80, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(q)
	if q == 72 {
		goto q
	}
	if q == 0 {
		goto r
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn794(m, b+352, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
s:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 384
	return
d:
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	Fn584(m, b+352, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
k:
	r = float64(0)
	t = 0
	l = j + base.I32_trunc_sat_f64_u(x)
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(Q) < 2 {
		f = r
		h = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(R) < 2 {
		f = r
		h = t
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+S)+8))
	if d == 0 {
		f = r
		h = t
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		f = base.F64_reinterpret_i64(d)
		h = 1
		goto b
	}
	if d&4398046511104 != 0 {
		v = b + 352
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto b
a:
	return
g:
	H = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn584(m, b+352, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
f:
	Fn1758(m, 42, 31384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = float64(0)
	u = 0
	o = j + base.I32_trunc_sat_f64_u(y)
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(V) < 3 {
		g = s
		i = u
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(W) < 3 {
		g = s
		i = u
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+X)+16))
	if e == 0 {
		g = s
		i = u
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		g = base.F64_reinterpret_i64(e)
		i = 1
		goto c
	}
	if e&4398046511104 != 0 {
		w = b + 352
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto h
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	i = int64(uint64(e)>>43) & 255
	goto c
o:
	Fn1758(m, 42, 42608)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	Fn1834(m, base.I32_trunc_sat_f64_u(z), 1, b+112)
	a = m.M
	goto p
i:
	Fn1758(m, 42, 31432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1758(m, 42, 42608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Fn1834(m, base.I32_trunc_sat_f64_u(A), 2, b+48)
	a = m.M
	goto s
}
func Fn1039(m *base.Module, l0 int32) int32 {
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
	Fn797(m, b+128, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	G = 304
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+304))
	H = r + G
	if r < 4 {
		s = G
		t = 374761393
		goto g
	}
	n = 308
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
	Fn503(m, b+128, b+64)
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
	if S == 304 {
		f = j
		goto b
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(S)
	al = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	aL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aw = Fn1850(m, b+16, b)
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
	if ah == 304 {
		f = E
		goto b
	}
	an = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(ah)
	ao = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aF = Fn1850(m, b+48, b+32)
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
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, b, k, R, e, u, S, T, l, n, c, U, aI, V, aJ, W int32
	var X, aK, aL, Y, aM, Z, aa, aN, aO, v, d, ab, o, f, w, ac int32
	var aP, ad, ae, aQ, aR, aS, af, aT, aU, x, aV, ag, ah, ai, aj, aW int32
	var ak, al, aX, aY, am, an, y int32
	var aZ, p, ao, z, g, ap, A, aq, ar, B, C, as, D, h, at, E float64
	var au, av, F, G, aw, H, i, ax, I, ay, az, J, K, a0, a1, aA float64
	var L, j, aB, N, aC, aD, O, P float64
	var Q, q, aE, a2, r, aF, a3, s, a4, a5, t, aG, a6 int64
	_, _, _, _, _ = aJ, aM, aP, aS, aW
	aH = m.G0
	b = aH - 160
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = base.I32_trunc_sat_f64_u(aZ)
	e = k + R
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < 1 {
		goto b
	}
	S = l1 - l0
	p = base.F64_convert_i32_u(R)
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	T = 0
	l = T
	n = T
q:
	c = l
r:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = base.B2i32(Q == 195)
	V = base.B2i32(-1 < c) & aI
	if V != 0 {
		goto s
	}
	z = base.F64_convert_i32_s(U)
t:
	g = base.F64_convert_i32_s(c)
	aJ = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	if base.F64_gt(z, g) == 0 {
		goto c
	}
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = g
		goto d
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		W = 0
		goto u
	}
	ap = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ap)), g)
	if base.F64_lt(A, float64(0)) != 0 {
		goto v
	}
	aq = A
w:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
u:
	B = base.F64_convert_i32_s(W)
d:
	X = k + base.I32_trunc_sat_f64_u(base.F64_add(B, p))
x:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	C = base.F64_convert_i32_u(aK)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = C
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aE = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	aL = Fn1863(m, b+112, b+96)
	a = m.M
	switch aL {
	case 0, 2:
		goto y
	default:
	}
z:
	d = c
	ab = 1
A:
	if d-l != S {
		goto f
	}
	if S < 1 {
		y = n
		goto a
	}
	o = l0
	f = l
	w = l0<<1 + k + 4
B:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 195 {
		goto C
	}
	if -1 < f {
		goto D
	}
C:
	H = base.F64_convert_i32_s(ac)
E:
	i = base.F64_convert_i32_s(f)
	aP = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	if base.F64_gt(H, i) == 0 {
		goto g
	}
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) != 0 {
		J = i
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ad = 0
		goto F
	}
	ax = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ax)), i)
	if base.F64_lt(I, float64(0)) != 0 {
		goto G
	}
	ay = I
H:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
F:
	J = base.F64_convert_i32_s(ad)
h:
	ae = k + base.I32_trunc_sat_f64_u(base.F64_add(J, p))
I:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	K = base.F64_convert_i32_u(aQ)
i:
	aR = *(*int32)(unsafe.Add(a, _consts[122]))
	if aR <= o {
		x = -1
		goto j
	}
	aS = 0
	a0 = *(*float64)(unsafe.Add(a, _consts[123]))
	af = base.I32_trunc_sat_f64_u(a0)
	a1 = *(*float64)(unsafe.Add(a, _consts[124]))
	if base.F64_eq(a1, float64(0)) != 0 {
		goto J
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(w+af))))
	x = aT
j:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(x)
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	aV = Fn1863(m, b+48, b+32)
	a = m.M
	switch aV {
	case 0, 2:
		goto f
	default:
	}
	ag = 1
	ah = o + ag
	if l1 == ah {
		y = n
		goto a
	}
	o = ah
	f = f + ag
	w = w + 2
	goto B
a:
	m.G0 = b + 160
	return y
b:
	y = -1
	goto a
K:
	d = v
	ab = 0
	goto A
s:
	ao = base.F64_convert_i32_s(U)
	if base.F64_lt(base.F64_convert_i32_u(c), ao) == 0 {
		z = ao
		goto t
	}
	X = e + c
	goto x
c:
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		C = ar
		goto e
	}
	if base.F64_le(z, g) != 0 {
		C = ar
		goto e
	}
	B = g
	goto d
v:
	aq = base.F64_add(A, ap)
	goto w
y:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if V != 0 {
		goto L
	}
	D = base.F64_convert_i32_s(Y)
M:
	h = base.F64_convert_i32_s(c)
	aM = base.B2i32(c < 0)
	if c < 0 {
		goto k
	}
	if base.F64_gt(D, h) == 0 {
		goto k
	}
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) != 0 {
		F = h
		goto l
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		Z = 0
		goto N
	}
	at = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), at)), h)
	if base.F64_lt(E, float64(0)) != 0 {
		goto O
	}
	au = E
P:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
N:
	F = base.F64_convert_i32_s(Z)
l:
	aa = k + base.I32_trunc_sat_f64_u(base.F64_add(F, p))
Q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	G = base.F64_convert_i32_u(aN)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = G
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	aF = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	aO = Fn1863(m, b+80, b+64)
	a = m.M
	switch aO {
	case 0, 2:
		goto R
	default:
		goto z
	}
L:
	as = base.F64_convert_i32_s(Y)
	if base.F64_lt(base.F64_convert_i32_u(c), as) == 0 {
		D = as
		goto M
	}
	aa = e + c
	goto Q
k:
	av = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		G = av
		goto m
	}
	if base.F64_le(D, h) != 0 {
		G = av
		goto m
	}
	F = h
	goto l
O:
	au = base.F64_add(E, at)
	goto P
R:
	v = c + 1
	if v < u {
		c = v
		goto r
	}
	goto K
f:
	ai = 0
	if ab == ai {
		am = ai
		goto S
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.B2i32(d < 0)
	if d < 0 {
		goto T
	}
	if Q == 195 {
		goto U
	}
T:
	L = base.F64_convert_i32_s(aj)
V:
	j = base.F64_convert_i32_s(d)
	if d < 0 {
		goto n
	}
	if base.F64_gt(L, j) == 0 {
		goto n
	}
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) != 0 {
		O = j
		goto o
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ak = 0
		goto W
	}
	aB = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aB)), j)
	if base.F64_lt(N, float64(0)) != 0 {
		goto X
	}
	aC = N
Y:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
W:
	O = base.F64_convert_i32_s(ak)
o:
	al = k + base.I32_trunc_sat_f64_u(base.F64_add(O, p))
Z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	P = base.F64_convert_i32_u(aX)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = P
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	aG = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	aY = Fn1863(m, b+16, b)
	a = m.M
	am = base.B2i32(aY&-3 != 0)
S:
	an = d + 1
	if an < u {
		l = an
		n = am + n
		goto q
	}
	goto b
D:
	aw = base.F64_convert_i32_s(ac)
	if base.F64_lt(base.F64_convert_i32_u(f), aw) == 0 {
		H = aw
		goto E
	}
	ae = e + f
	goto I
g:
	az = math.Float64frombits(uint64(0x7ff8000000000000))
	if f < 0 {
		K = az
		goto i
	}
	if base.F64_le(H, i) != 0 {
		K = az
		goto i
	}
	J = i
	goto h
G:
	ay = base.F64_add(I, ax)
	goto H
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k+(o+af)+4))))
	x = aU
	goto j
U:
	aA = base.F64_convert_i32_s(aj)
	if base.F64_lt(base.F64_convert_i32_u(d), aA) == 0 {
		L = aA
		goto V
	}
	al = e + d
	goto Z
n:
	aD = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < 0 {
		P = aD
		goto p
	}
	if base.F64_le(L, j) != 0 {
		P = aD
		goto p
	}
	O = j
	goto o
X:
	aC = base.F64_add(N, aB)
	goto Y
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, bE, b float64
	var an, o, w, x, f, ao, ap, p, h, q, i, aq, j, c, r, y int32
	var z, ar, A, as, B, at, au, av, aw, ax, C, D, ay, E, az, aA int32
	var aB, F, G, aC, H, aD, aE, aF, aG, aH, aI, s, g, I, J, aJ int32
	var K, aK, L, aL, aM, aN, aO, aP, N, O, aQ, P, aR, aS, aT, Q int32
	var R, aU, S, aV, aW, aX, aY, aZ, a0, a1, t, a2, k, l, a3, n int32
	var d, u, T, U, a4, V, a5, W, a6, a7, a8, a9, ba, X, Y, bb int32
	var Z, bc, bd, be, aa, ab, bf, ac, bg, bh, bi, bj, bk, bl, v, ad int32
	var ae, bm, af, bn, ag, bo, bp, bq, br, bs, ah, bt, ai, aj, bu, bv int32
	var bw, ak, al, bx, am, by, bz, bA, bB, bC, bD int32
	e = float64(0)
	an = l2 + -1
	if an < 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bE)
	x = *(*int32)(unsafe.Add(a, uint32(o+w)))
	f = o + 34540
	ao = 2147483647
	if uint32(w) < uint32(ao) {
		goto g
	}
	ap = ao
h:
	p = o + ap
	h = an
i:
	q = h + -1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<1)+4)))
	if h != 0 {
		goto j
	}
	j = q
	c = i
c:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = r
	y = r
	z = r
	ar = r
k:
	A = y + 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(f+y))))
	B = int32(int64(as&127<<(uint(z)%32)) | int64(ar))
	if as < 0 {
		y = A
		z = z + 7
		ar = B
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = A
	if B < 1 {
		goto e
	}
	at = 0
	au = A
	av = at
	aw = at
l:
	ax = 0
	C = au
	D = ax
	ay = ax
m:
	E = C + 1
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+C))))
	aA = int32(int64(az&127<<(uint(D)%32)) | int64(ay))
	if az < 0 {
		C = E
		D = D + 7
		ay = aA
		goto m
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = E
	F = E
	G = aB
	aC = aB
n:
	H = F + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	aE = int32(int64(aD&127<<(uint(G)%32)) | int64(aC))
	if aD < 0 {
		F = H
		G = G + 7
		aC = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = H
	aF = aA + aw
	if c < aF {
		goto e
	}
	aG = aE + aF
	if c <= aG {
		goto o
	}
	aH = 1
	aI = av + aH
	if aI != B {
		au = H
		av = aI
		aw = aG + aH
		goto l
	}
e:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = s
	g = o + 34180
	I = s
	J = s
	aJ = s
p:
	K = I + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g+I))))
	L = int32(int64(aK&127<<(uint(J)%32)) | int64(aJ))
	if aK < 0 {
		I = K
		J = J + 7
		aJ = L
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = K
	if L < 1 {
		b = e
		goto a
	}
	aL = 0
	aM = K
	aN = aL
	aO = aL
q:
	aP = 0
	N = aM
	O = aP
	aQ = aP
r:
	P = N + 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g+N))))
	aS = int32(int64(aR&127<<(uint(O)%32)) | int64(aQ))
	if aR < 0 {
		N = P
		O = O + 7
		aQ = aS
		goto r
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = P
	Q = P
	R = aT
	aU = aT
s:
	S = Q + 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g+Q))))
	aW = int32(int64(aV&127<<(uint(R)%32)) | int64(aU))
	if aV < 0 {
		Q = S
		R = R + 7
		aU = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = S
	aX = aS + aO
	if c < aX {
		b = e
		goto a
	}
	aY = aW + aX
	if c <= aY {
		goto t
	}
	aZ = 1
	a0 = aN + aZ
	if a0 != L {
		aM = S
		aN = a0
		aO = aY + aZ
		goto q
	}
	b = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	return
g:
	ap = w
	goto h
u:
	b = e
	goto a
j:
	if i&64512 != 56320 {
		j = q
		c = i
		goto c
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+q<<1)+4)))
	if aq&64512 != 55296 {
		j = q
		c = i
		goto c
	}
	j = h + -2
	c = i + aq<<10 + -56613888
	goto c
o:
	if 0 <= j {
		h = j
		goto i
	}
	goto u
t:
	a1 = l2 + 1
	if x <= a1 {
		goto b
	}
	t = a1
v:
	a2 = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(p+t<<(uint(a2)%32))+4)))
	l = t + a2
	if l < x {
		goto w
	}
	n = l
	d = k
d:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = u
	T = u
	U = u
	a4 = u
x:
	V = T + 1
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	W = int32(int64(a5&127<<(uint(U)%32)) | int64(a4))
	if a5 < 0 {
		T = V
		U = U + 7
		a4 = W
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = V
	if W < 1 {
		goto f
	}
	a6 = 0
	a7 = V
	a8 = a6
	a9 = a6
y:
	ba = 0
	X = a7
	Y = ba
	bb = ba
z:
	Z = X + 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(f+X))))
	bd = int32(int64(bc&127<<(uint(Y)%32)) | int64(bb))
	if bc < 0 {
		X = Z
		Y = Y + 7
		bb = bd
		goto z
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = Z
	aa = Z
	ab = be
	bf = be
A:
	ac = aa + 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(f+aa))))
	bh = int32(int64(bg&127<<(uint(ab)%32)) | int64(bf))
	if bg < 0 {
		aa = ac
		ab = ab + 7
		bf = bh
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = ac
	bi = bd + a9
	if d < bi {
		goto f
	}
	bj = bh + bi
	if d <= bj {
		goto B
	}
	bk = 1
	bl = a8 + bk
	if bl != W {
		a7 = ac
		a8 = bl
		a9 = bj + bk
		goto y
	}
f:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = v
	ad = v
	ae = v
	bm = v
C:
	af = ad + 1
	bn = int32(*(*int8)(unsafe.Add(a, uint32(g+ad))))
	ag = int32(int64(bn&127<<(uint(ae)%32)) | int64(bm))
	if bn < 0 {
		ad = af
		ae = ae + 7
		bm = ag
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = af
	if ag < 1 {
		goto b
	}
	bo = 0
	bp = af
	bq = bo
	br = bo
D:
	bs = 0
	ah = bp
	bt = bs
	ai = bs
E:
	aj = ah + 1
	bu = int32(*(*int8)(unsafe.Add(a, uint32(g+ah))))
	bv = int32(int64(bu&127<<(uint(ai)%32)) | int64(bt))
	if bu < 0 {
		ah = aj
		bt = bv
		ai = ai + 7
		goto E
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = aj
	ak = aj
	al = bw
	bx = bw
F:
	am = ak + 1
	by = int32(*(*int8)(unsafe.Add(a, uint32(g+ak))))
	bz = int32(int64(by&127<<(uint(al)%32)) | int64(bx))
	if by < 0 {
		ak = am
		al = al + 7
		bx = bz
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = am
	bA = bv + br
	if d < bA {
		goto b
	}
	bB = bz + bA
	if d <= bB {
		b = e
		goto a
	}
	bC = 1
	bD = bq + bC
	if bD != ag {
		bp = am
		bq = bD
		br = bB + bC
		goto D
	}
b:
	b = float64(1)
	goto a
w:
	if k&64512 != 55296 {
		n = l
		d = k
		goto d
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p+l<<1)+4)))
	if a3&64512 != 56320 {
		n = l
		d = k
		goto d
	}
	n = t + 2
	d = k<<10 + a3 + -56613888
	goto d
B:
	if n < x {
		t = n
		goto v
	}
	goto b
	goto b
}
func Fn1071(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn577(m, b+176, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = aK
	goto d
p:
	Fn1758(m, 42, 2904)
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
	Fn477(m, b+176, b+96)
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
	N = 4658762708282245120
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	y = Fn1863(m, b+80, b+64)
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
	al = *(*int32)(unsafe.Add(a, uint32(h)+2976))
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
	Fn694(m, b+144, b+32)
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
	A = Fn1863(m, b+16, b)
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
	Fn477(m, b+176, b+48)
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
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, z, A, B, f, C, D, E, F, l, n int32
	var G, H, I, J, K, L, N, o, p, O, P, Q, g, R, S, T int32
	var h, U, V, W int32
	var e, X, Y, q, Z, aa, j, ab, ac, ad, ae, af, ag, ah, ai, c int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var r, s, t, u, k, aN, aO float64
	_, _ = S, V
	v = m.G0
	b = v - 2560
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(w-(b+464)) < 131073 {
		goto d
	}
	Fn390(m, b+464)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch y + -12 {
	case 0:
		goto h
	default:
	case 19:
		goto i
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn1867(m, b+432, b+128, 6280, 1286760)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if K == 6 {
		goto j
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn1158(m, b+384, b+112, b+96, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
f:
	m.G0 = b + 2560
	return
a:
	return
g:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto f
b:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn702(m, b+448, b+160, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
k:
	T = m.G0
	h = T - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561770
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	V = Fn1732(m, U, 33561788, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561770
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	S = Fn1732(m, R, 33561788, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	Fn554(m, l0, b+368, b+352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
h:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Fn993(m, b+400, b+336)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(q+-1) {
		goto m
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+400))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
n:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	Fn1867(m, b+416, b+304, 6280, 1286688)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if D == 6 {
		goto o
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	Fn1158(m, b+384, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	goto g
m:
	if q == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	i = b + 320
	j = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if j != 1 {
		goto q
	}
	t = *(*float64)(unsafe.Add(a, uint32(i)))
	u = float64(0)
	f = base.F64_gt(t, u) | base.F64_lt(t, u)
c:
	if f == 0 {
		goto b
	}
	goto n
q:
	k = *(*float64)(unsafe.Add(a, uint32(i)))
	if j&-129 == 67 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[5]))
		B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(k))))
		f = base.B2i32(B != z)
		goto c
	}
	if j == 4 {
		f = base.F64_ne(k, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(k) != 0)
	goto c
o:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+416))
	l = base.I32_trunc_sat_f64_u(aN)
	n = *(*int32)(unsafe.Add(a, uint32(F+l)))
	if 1274 <= uint32(n) {
		goto l
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	G = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[126])))
	m.T0[G].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(l)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
j:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+432))
	o = base.I32_trunc_sat_f64_u(aO)
	p = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if 1274 <= uint32(p) {
		goto k
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	O = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[126])))
	m.T0[O].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(o)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, i, z, A, B, f, C, D, E, F, l, n int32
	var G, H, I, J, K, L, N, o, p, O, P, Q, g, R, S, T int32
	var h, U, V, W int32
	var c, X, Y, q, Z, aa, j, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, d, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var r, s, t, u, k, aZ, a0 float64
	_, _ = S, V
	v = m.G0
	b = v - 2608
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(w-(b+528)) < 131073 {
		goto d
	}
	Fn390(m, b+528)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch y + -12 {
	case 0:
		goto h
	default:
	case 19:
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	Fn1867(m, b+496, b+144, 6288, 1287192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if K == 6 {
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn1165(m, b+448, b+128, b+112, b+96, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
f:
	m.G0 = b + 2608
	return
a:
	return
g:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto f
b:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn475(m, b+512, b+192, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
k:
	T = m.G0
	h = T - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561770
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	V = Fn1732(m, U, 33561788, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561770
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	S = Fn1732(m, R, 33561788, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	Fn484(m, l0, b+432, b+416, b+400)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
h:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	Fn993(m, b+464, b+384)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(q+-1) {
		goto m
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+464))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
n:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	Fn1867(m, b+480, b+352, 6288, 1287120)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if D == 6 {
		goto o
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	Fn1165(m, b+448, b+336, b+320, b+304, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	goto g
m:
	if q == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	i = b + 368
	j = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if j != 1 {
		goto q
	}
	t = *(*float64)(unsafe.Add(a, uint32(i)))
	u = float64(0)
	f = base.F64_gt(t, u) | base.F64_lt(t, u)
c:
	if f == 0 {
		goto b
	}
	goto n
q:
	k = *(*float64)(unsafe.Add(a, uint32(i)))
	if j&-129 == 67 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[5]))
		B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(k))))
		f = base.B2i32(B != z)
		goto c
	}
	if j == 4 {
		f = base.F64_ne(k, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(k) != 0)
	goto c
o:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	l = base.I32_trunc_sat_f64_u(aZ)
	n = *(*int32)(unsafe.Add(a, uint32(F+l)))
	if 1274 <= uint32(n) {
		goto l
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	G = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[126])))
	m.T0[G].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(l)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
j:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	o = base.I32_trunc_sat_f64_u(a0)
	p = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if 1274 <= uint32(p) {
		goto k
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	O = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[126])))
	m.T0[O].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(o)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1797(m *base.Module, l0 int32) {
	a := m.M
	var d, J, at, au, c, b, aS, av, aT, K, aU, aV, aW, aX, aY, L int32
	var aw, ax, N, aZ, O, ay, az, e, s, P, a0, Q, a1, a2, R, S int32
	var h, a3, a4, a5, T, a6, t, aA, a7, U, V, i, a8, a9, ba, W int32
	var aB, bb, aC, aD, aE, bc, j, aF, bd, be, bf, bg, bh, X, aG, aH int32
	var u, bi, bj, Y, v, bk, bl, bm, Z, bn, bo, aI, bp, bq, br, bs int32
	var bt, bu, bv, k, l, aJ, aa, aK, f, w, ab, bw, ac, bx, by, ad int32
	var ae, n, bz, bA, bB, af, bC, x, aL, bD, ag, ah, o, bE, bF, bG int32
	var ai, aM, aj, ak, aN, aO, g, y, al, bH, am, bI, bJ, an, ao, p int32
	var bK, bL, bM, ap, bN, z, aP, bO, aq, ar, q, bP, bQ, bR, as, aQ int32
	var bS, bT, A, bU, r, bV, bW, aR, B, C int64
	var D, bX, E, bY, F, bZ, G, b0, H, b1, I, b2 float64
	_, _, _, _, _, _, _ = a2, a7, br, by, bD, bJ, bO
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	J = d + l0
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(at) < uint32(au) {
		goto q
	}
	c = au
r:
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if b != l0+16 {
		goto s
	}
	if l0 < 1 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[12]))
	av = int32(uint32(l0) >> 5)
	bS = *(*int64)(unsafe.Add(a, uint32(aS+av&67108608+av&224)))
	if int64(uint64(bS)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, _consts[88]))
	K = int32(uint32(l0) >> 13)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+K))))
	switch aU + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	return
q:
	c = at
	goto r
s:
	if b < 1 {
		goto a
	}
	bb = 0
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = int32(uint32(b) >> 5)
	bU = *(*int64)(unsafe.Add(a, uint32(aC+aD&67108608+aD&224)))
	aE = int32(uint32(b) >> 4)
	r = int64(1) << (uint(base.I64_extend_i32_u(aE)) % 64)
	if bU&r == 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, _consts[88]))
	j = int32(uint32(b) >> 13)
	aF = bc + j
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	switch bd + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		X = bb
	}
j:
	aG = 3
	aH = int32(uint32(X) >> (uint(aG) % 32))
	u = aC + int32(uint32(b)>>8)&8388604<<(uint(aG)%32)
	bV = *(*int64)(unsafe.Add(a, uint32(u)))
	if bV&r == 0 {
		goto f
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[133]))
	if bj == bi {
		goto z
	}
	bW = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if bW&r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
z:
	aR = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aR&r != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aR | r
f:
	if uint32(c) < uint32(aH) {
		goto A
	}
	Y = aH
B:
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	if v != 0 {
		goto C
	}
	k = d
	l = 0
e:
	if Y == 0 {
		goto a
	}
	aJ = Y
	aa = k + b
D:
	B = *(*int64)(unsafe.Add(a, uint32(aa)))
	if uint64(B) < 18444492273895866368 {
		goto b
	}
	aK = base.I32_wrap_i64(int64(uint64(B) >> 43))
	f = aK & 255
	if uint32(f) < 3 {
		goto b
	}
	w = base.I32_wrap_i64(B)
	if f != 4 {
		goto E
	}
	if B&4398046511104 == 0 {
		goto b
	}
	F = base.F64_add(base.F64_convert_i32_u(w), float64(2.251799813685248e+15))
	ab = 4
	bw = *(*int32)(unsafe.Add(a, _consts[127]))
	if bw != 0 {
		goto F
	}
	Fn1773(m, F, ab)
	a = m.M
b:
	aM = aJ + -1
	if aM != 0 {
		aJ = aM
		aa = aa + 8
		goto D
	}
	goto a
k:
	if N == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	O = d + b
	ay = N
G:
	A = *(*int64)(unsafe.Add(a, uint32(O)))
	if uint64(A) < 18444492273895866368 {
		goto c
	}
	az = base.I32_wrap_i64(int64(uint64(A) >> 43))
	e = az & 255
	if uint32(e) < 3 {
		goto c
	}
	s = base.I32_wrap_i64(A)
	if e != 4 {
		goto H
	}
	if A&4398046511104 == 0 {
		goto c
	}
	D = base.F64_add(base.F64_convert_i32_u(s), float64(2.251799813685248e+15))
	P = 4
	a0 = *(*int32)(unsafe.Add(a, _consts[127]))
	if a0 != 0 {
		goto I
	}
	Fn1773(m, D, P)
	a = m.M
c:
	aB = ay + -1
	if aB != 0 {
		O = O + 8
		ay = aB
		goto G
	}
	goto a
t:
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[11])))
	if uint64(bT) < uint64(base.I64_extend_i32_u(c)<<3+base.I64_extend_i32_u(b)) {
		goto a
	}
	N = c
	goto k
l:
	if uint32(L) <= 15 {
		goto a
	}
	aw = int32(uint32(L+-16) >> 3)
	if uint32(c) < uint32(aw) {
		goto J
	}
	ax = aw
K:
	N = ax
	goto k
v:
	aX = *(*int32)(unsafe.Add(a, _consts[89]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+K*12)+8))
	L = aY << 13
	goto l
u:
	aV = *(*int32)(unsafe.Add(a, _consts[89]))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+K*12))))
	L = aW
	goto l
J:
	ax = c
	goto K
H:
	if s == 0 {
		goto c
	}
	if uint32(aZ) <= uint32(s) {
		goto L
	}
	if az&127 == 67 {
		goto c
	}
L:
	E = base.F64_convert_i32_u(s)
	a6 = *(*int32)(unsafe.Add(a, _consts[127]))
	if a6 != 0 {
		goto M
	}
	Fn1773(m, E, e)
	a = m.M
m:
	goto c
I:
	Q = base.I32_trunc_sat_f64_s(D)
	if Q == 0 {
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if Q < 1 {
		goto N
	}
	if !(uint32(Q) < uint32(a1)) {
	}
N:
	a2 = 0
	R = *(*int32)(unsafe.Add(a, _consts[128]))
	S = *(*int32)(unsafe.Add(a, _consts[129]))
	if S == 16 {
		h = R << 4
		a3 = 0
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))) = a3
		a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))) = P
		bX = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
		*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))) = D
		*(*int32)(unsafe.Add(a, _consts[128])) = (R + 1) & 15
		Fn1773(m, bX, a4)
		a = m.M
		goto c
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[130]))) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[131]))) = P
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[132]))) = D
	goto c
M:
	t = base.I32_trunc_sat_f64_s(E)
	if t != 0 {
		goto O
	}
	if e != 4 {
		goto g
	}
O:
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	if e&-129 != 67 {
		goto P
	}
	if uint32(t) < uint32(aA) {
		goto g
	}
P:
	if t < 1 {
		goto Q
	}
	if !(uint32(t) < uint32(aA)) {
	}
Q:
	a7 = 0
	U = *(*int32)(unsafe.Add(a, _consts[128]))
	V = *(*int32)(unsafe.Add(a, _consts[129]))
	if V != 16 {
		goto R
	}
	i = U << 4
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131]))) = e
	bY = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[132]))) = E
	*(*int32)(unsafe.Add(a, _consts[128])) = (U + 1) & 15
	Fn1773(m, bY, a9)
	a = m.M
	goto m
g:
	goto m
R:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[130]))) = ba
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131]))) = e
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[132]))) = E
	goto g
w:
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(aj) <= uint32(b) {
		goto a
	}
	if uint64(base.I64_extend_i32_u(aj)) < uint64(base.I64_extend_i32_u(c)<<3+base.I64_extend_i32_u(b)) {
		goto a
	}
	if c == 0 {
		goto a
	}
	ak = d + b
	aN = c
S:
	C = *(*int64)(unsafe.Add(a, uint32(ak)))
	if uint64(C) < 18444492273895866368 {
		goto d
	}
	aO = base.I32_wrap_i64(int64(uint64(C) >> 43))
	g = aO & 255
	if uint32(g) < 3 {
		goto d
	}
	y = base.I32_wrap_i64(C)
	if g != 4 {
		goto T
	}
	if C&4398046511104 == 0 {
		goto d
	}
	H = base.F64_add(base.F64_convert_i32_u(y), float64(2.251799813685248e+15))
	al = 4
	bH = *(*int32)(unsafe.Add(a, _consts[127]))
	if bH != 0 {
		goto U
	}
	Fn1773(m, H, al)
	a = m.M
d:
	aQ = aN + -1
	if aQ != 0 {
		ak = ak + 8
		aN = aQ
		goto S
	}
	goto a
y:
	bg = *(*int32)(unsafe.Add(a, _consts[89]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+j*12)+8))
	X = bh << 13
	goto j
x:
	be = *(*int32)(unsafe.Add(a, _consts[89]))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+j*12))))
	X = bf
	goto j
A:
	Y = c
	goto B
C:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	switch bk + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		k = d
		l = v
		goto e
	}
n:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = 250
	*(*uint8)(unsafe.Add(a, uint32(bs+aE))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	k = bv
	l = bu
	goto e
W:
	if b&8191 != 0 {
		k = d
		l = v
		goto e
	}
	goto n
V:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[89]))
	Z = bm + j*12
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if bn&8 == bl {
		aI = j
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aI = bo
X:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bq = base.I32_rem_u_s(b-aI<<13, bp)
	if bq == 0 {
		goto n
	}
	k = d
	l = v
	goto e
E:
	if w == 0 {
		goto b
	}
	if uint32(l) <= uint32(w) {
		goto Y
	}
	if aK&127 == 67 {
		goto b
	}
Y:
	G = base.F64_convert_i32_u(w)
	bC = *(*int32)(unsafe.Add(a, _consts[127]))
	if bC != 0 {
		goto Z
	}
	Fn1773(m, G, f)
	a = m.M
o:
	goto b
F:
	ac = base.I32_trunc_sat_f64_s(F)
	if ac == 0 {
	}
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	if ac < 1 {
		goto aa
	}
	if !(uint32(ac) < uint32(bx)) {
	}
aa:
	by = 0
	ad = *(*int32)(unsafe.Add(a, _consts[128]))
	ae = *(*int32)(unsafe.Add(a, _consts[129]))
	if ae == 16 {
		n = ad << 4
		bz = 0
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130]))) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131]))) = ab
		bZ = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
		*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[132]))) = F
		*(*int32)(unsafe.Add(a, _consts[128])) = (ad + 1) & 15
		Fn1773(m, bZ, bA)
		a = m.M
		goto b
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[130]))) = bB
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[131]))) = ab
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[132]))) = F
	goto b
Z:
	x = base.I32_trunc_sat_f64_s(G)
	if x != 0 {
		goto ab
	}
	if f != 4 {
		goto h
	}
ab:
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&-129 != 67 {
		goto ac
	}
	if uint32(x) < uint32(aL) {
		goto h
	}
ac:
	if x < 1 {
		goto ad
	}
	if !(uint32(x) < uint32(aL)) {
	}
ad:
	bD = 0
	ag = *(*int32)(unsafe.Add(a, _consts[128]))
	ah = *(*int32)(unsafe.Add(a, _consts[129]))
	if ah != 16 {
		goto ae
	}
	o = ag << 4
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130]))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131]))) = f
	b0 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[132]))) = G
	*(*int32)(unsafe.Add(a, _consts[128])) = (ag + 1) & 15
	Fn1773(m, b0, bF)
	a = m.M
	goto o
h:
	goto o
ae:
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[130]))) = bG
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131]))) = f
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[132]))) = G
	goto h
T:
	if y == 0 {
		goto d
	}
	if uint32(aj) <= uint32(y) {
		goto af
	}
	if aO&127 == 67 {
		goto d
	}
af:
	I = base.F64_convert_i32_u(y)
	bN = *(*int32)(unsafe.Add(a, _consts[127]))
	if bN != 0 {
		goto ag
	}
	Fn1773(m, I, g)
	a = m.M
p:
	goto d
U:
	am = base.I32_trunc_sat_f64_s(H)
	if am == 0 {
	}
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	if am < 1 {
		goto ah
	}
	if !(uint32(am) < uint32(bI)) {
	}
ah:
	bJ = 0
	an = *(*int32)(unsafe.Add(a, _consts[128]))
	ao = *(*int32)(unsafe.Add(a, _consts[129]))
	if ao == 16 {
		p = an << 4
		bK = 0
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130]))) = bK
		bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131]))) = al
		b1 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
		*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[132]))) = H
		*(*int32)(unsafe.Add(a, _consts[128])) = (an + 1) & 15
		Fn1773(m, b1, bL)
		a = m.M
		goto d
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = ao + 1
	ap = (an + ao) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[130]))) = bM
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[131]))) = al
	*(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[132]))) = H
	goto d
ag:
	z = base.I32_trunc_sat_f64_s(I)
	if z != 0 {
		goto ai
	}
	if g != 4 {
		goto i
	}
ai:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	if g&-129 != 67 {
		goto aj
	}
	if uint32(z) < uint32(aP) {
		goto i
	}
aj:
	if z < 1 {
		goto ak
	}
	if !(uint32(z) < uint32(aP)) {
	}
ak:
	bO = 0
	aq = *(*int32)(unsafe.Add(a, _consts[128]))
	ar = *(*int32)(unsafe.Add(a, _consts[129]))
	if ar != 16 {
		goto al
	}
	q = aq << 4
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131]))) = g
	b2 = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[132]))) = I
	*(*int32)(unsafe.Add(a, _consts[128])) = (aq + 1) & 15
	Fn1773(m, b2, bQ)
	a = m.M
	goto p
i:
	goto p
al:
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = ar + 1
	as = (aq + ar) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[130]))) = bR
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[131]))) = g
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[132]))) = I
	goto i
}
func Fn1853(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var bg, b, bh, w, bi, c, ae, af, ag, h, x, y, bj, bk, bl, p int32
	var bm, z, A, ah, B, bn, ai, aj, bo, ak, k, bp, al, l, am, d int32
	var C, D, q, an, bq, ao, E, br, ap, aq, bs, e, ar, as, r, s int32
	var at, au, av, F, aw, ax, ay, bt, az, G, bu, bv, aA, H, aB, I int32
	var bw, J, aC, bx, aD, K, aE, L, aF, by, N, bz, aG, bA, f, aH int32
	var aI, t, aJ, bB, aK, O, bC, n, aL, aM, P, aN, Q, bD, R, aO int32
	var bE, aP, S, g, T, bF, aQ, aR, aS, U, aT, V, aU, W, bG, aV int32
	var aW, bH, aX, aY, aZ, a0, a1, X, a2, Y, a3, Z, bI, a4, i, aa int32
	var bJ, a5, o, bK, j int32
	var bL, u, a6, a7, bM, bN, bO, ab, a8, v, bP, bQ, bR, bS, ac, a9 int64
	var ba, bT, bb, ad, bc, bU, bV, bW, bX, bY, bZ, bd, be int64
	var bf, b0 float64
	_, _, _ = br, bz, bC
	bg = m.G0
	b = bg - 176
	m.G0 = b
	bh = Fn1852(m, l0, b+168, b+164)
	a = m.M
	if bh == 0 {
		goto j
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	w = 0
	u = bL
k:
	a6 = 10
	a7 = base.I64_div_u_s(u, a6)
	bi = base.I32_wrap_i64(u-a7*a6) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+128+w))) = uint8(bi)
	c = w + 1
	if 9 < uint64(u) {
		w = c
		u = a7
		goto k
	}
	ae = c & 3
	if uint32(c) < 4 {
		z = 0
		goto l
	}
	af = 0
	ag = b + 128 + c
	h = l1
	x = af
m:
	y = ag + x
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y+-2))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(y+-3))))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(bl)
	p = x + -4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p+ag))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(bm)
	if af-c&-4 != p {
		h = h + 4
		x = p
		goto m
	}
	if ae == 0 {
		goto n
	}
	z = 0 - p
l:
	A = l1 + z
	ah = ae
	B = b + 128 - z + c + -1
o:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bn)
	ai = -1
	aj = ah + ai
	if aj != 0 {
		A = A + 1
		ah = aj
		B = B + ai
		goto o
	}
n:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo + c + -1
	ak = 1
	if c == ak {
		j = ak
		goto b
	}
	k = c
p:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+k))))
	if bp == 48 {
		goto q
	}
	j = k
b:
	m.G0 = b + 176
	return j
j:
	if uint64(base.I64_reinterpret_f64(l0)&9223372036854775807+-4503599627370496) < 9214364837600034816 {
		goto r
	}
	l = 1
s:
	am = l + -1
	d = l
	C = am
	D = l + 3
	q = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + -1
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = l0
	an = b + 48
	bq = m.G0
	ao = 16
	E = bq - ao
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = an
	br = Fn1721(m, b+128, 32, 33561683, an)
	a = m.M
	m.G0 = E + ao
	ap = 128
	aq = b + ap
	bs = m.G0
	e = bs - ap
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -1
	ar = e + 16
	Fn1135(m, ar, 0)
	a = m.M
	as = 1
	Fn1138(m, e, ar, as, as)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(e)))
	bf = Fn1919(m, bN, bM)
	a = m.M
	m.G0 = e + 128
	if base.F64_eq(bf, l0) != 0 {
		n = d
		goto c
	}
	bO = int64(*(*int8)(unsafe.Add(a, uint32(b)+128)))
	ab = bO + -48
	if uint32(d) < 2 {
		ad = ab
		goto d
	}
	if uint32(l+-2+q) < 3 {
		av = 2
		a9 = ab
		goto u
	}
	a8 = ab
	r = 0
v:
	v = 10
	s = b + 128 + r
	bP = int64(*(*int8)(unsafe.Add(a, uint32(s+2))))
	bQ = int64(*(*int8)(unsafe.Add(a, uint32(s+3))))
	at = 4
	bR = int64(*(*int8)(unsafe.Add(a, uint32(s+at))))
	bS = int64(*(*int8)(unsafe.Add(a, uint32(s+5))))
	ac = (((a8*v+bP)*v+bQ)*v+bR)*v + bS + -53328
	au = r + at
	if C&-4 != au {
		a8 = ac
		r = au
		goto v
	}
	if (am+q)&3 == 0 {
		ad = ac
		goto d
	}
	av = r + 6
	a9 = ac
u:
	F = b + 128 + av
	ba = a9
	aw = D & 3
w:
	bT = int64(*(*int8)(unsafe.Add(a, uint32(F))))
	bb = ba*10 + bT + -48
	ax = aw + -1
	if ax != 0 {
		F = F + 1
		ba = bb
		aw = ax
		goto w
	}
	ad = bb
d:
	if base.F64_lt(bf, l0) != 0 {
		goto x
	}
	bc = -1
y:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad + bc
	ay = b + 32
	bt = m.G0
	az = 16
	G = bt - az
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	bu = Fn1721(m, b+96, 24, 33561456, ay)
	a = m.M
	m.G0 = G + az
	if bu != d {
		goto z
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b)+96)))
	aA = b + 128
	H = -1
A:
	aB = 1
	I = H + aB
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aA+H+aB))))
	if bw != 0 {
		H = I
		goto A
	}
	if I != 0 {
		goto B
	}
	K = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 96 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	if 1 < uint32(d) {
		goto C
	}
	aE = 33562119
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	L = 16
	aF = b + L
	by = m.G0
	N = by - L
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aF
	bz = Fn1721(m, b+64, 32, 33561484, aF)
	a = m.M
	m.G0 = N + L
	aG = b + 64
	bA = m.G0
	f = bA - 128
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	aH = f + 16
	Fn1135(m, aH, 0)
	a = m.M
	aI = 1
	Fn1138(m, f, aH, aI, aI)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(f)))
	b0 = Fn1919(m, bV, bU)
	a = m.M
	m.G0 = f + 128
	if base.F64_eq(b0, l0) != 0 {
		goto E
	}
z:
	t = 1
	aJ = d + t
	if aJ != 17 {
		d = aJ
		C = C + t
		D = D + t
		q = q + t
		goto t
	}
F:
	*(*float64)(unsafe.Add(a, uint32(b))) = l0
	bB = m.G0
	aK = 16
	O = bB - aK
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	bC = Fn1721(m, b+128, 32, 33561677, b)
	a = m.M
	m.G0 = O + aK
	n = 17
c:
	aL = 1
	aM = b + 128
	P = -1
G:
	aN = 1
	Q = P + aN
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aM+P+aN))))
	if bD != 0 {
		P = Q
		goto G
	}
	if Q != 0 {
		goto H
	}
	S = 0
f:
	g = S + 1
I:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(T+-9) < 5 {
		goto g
	}
	switch T + -32 {
	case 0:
		goto g
	default:
		aX = g
		aY = T
	case 11:
		goto J
	case 13:
		goto K
	}
L:
	aZ = aY + -48
	if uint32(aZ&255) <= 9 {
		goto M
	}
	aa = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bJ)
	a5 = n + -1
	if a5 == 0 {
		goto N
	}
	base.MemoryCopy(m, l1+1, b+128|2, a5)
N:
	if n < 2 {
		j = aL
		goto b
	}
	o = n
O:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+o))))
	if bK == 48 {
		goto P
	}
	j = o
	goto b
q:
	al = k + -1
	if 2 < k {
		k = al
		goto p
	}
	j = al
	goto b
r:
	l = 15
	goto s
E:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if d != 17 {
		n = d
		goto c
	}
	goto F
x:
	bc = 1
	goto y
Q:
	K = aC
	goto e
B:
	J = 0
R:
	aC = aA + J
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bx == 101 {
		goto Q
	}
	aD = J + 1
	if I != aD {
		J = aD
		goto R
	}
	K = 0
	goto e
C:
	aE = 33561751
	goto D
S:
	S = aO
	goto f
H:
	R = 0
T:
	aO = aM + R
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bE == 101 {
		goto S
	}
	aP = R + 1
	if Q != aP {
		R = aP
		goto T
	}
	S = 0
	goto f
a:
	aa = i
	goto h
J:
	aW = g + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = aW
	aY = bH
	goto L
K:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aQ = bF + -48
	if uint32(aQ&255) <= 9 {
		goto U
	}
	aa = 0
	goto h
g:
	g = g + 1
	goto I
U:
	aR = 0
	aS = aQ
	U = g + 2
V:
	aT = -2147483648
	bd = base.I64_extend_i32_s(aR) * 10
	V = base.I32_wrap_i64(bd)
	if base.I32_wrap_i64(int64(uint64(bd)>>32)) != V>>31 {
		i = aT
		goto a
	}
	aU = aS & 255
	W = V - aU
	if base.B2i32(0 < aU)^base.B2i32(W < V) != 0 {
		i = aT
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aV = bG + -48
	if uint32(aV&255) < 10 {
		aR = W
		aS = aV
		U = U + 1
		goto V
	}
	i = W
	goto a
M:
	a0 = 0
	a1 = aZ
	X = aX + 1
W:
	a2 = 2147483647
	be = base.I64_extend_i32_s(a0) * 10
	Y = base.I32_wrap_i64(be)
	if base.I32_wrap_i64(int64(uint64(be)>>32)) != Y>>31 {
		i = a2
		goto a
	}
	a3 = a1 & 255
	Z = Y + a3
	if base.B2i32(a3 < 0)^base.B2i32(Z < Y) != 0 {
		i = a2
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a4 = bI + -48
	if uint32(a4&255) < 10 {
		a0 = Z
		a1 = a4
		X = X + 1
		goto W
	}
	i = Z
	goto a
i:
	j = aL
	goto b
P:
	if 2 < o {
		o = o + -1
		goto O
	}
	goto i
	goto i
}
func Fn1908(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var bd, b, az, aA, aB, aC, aD, aE, l, J, aF, n, K, aG, o, d int32
	var aH, e, aI, aJ, aK int32
	var aL, p, j, k, aM, aN, q, aO, r, aP, aQ, aR, L, N, aS, be int64
	var O, P, Q, aT, aU, R, S, bf, bg, T, v, w, U, V, W, aV int64
	var aW, x, c, y, aX, z, X, A, Y, aY, B, C, aZ, Z, a0, D int64
	var aa, ab, E, a1, ac, F, ad, ae, a2, af, a3, ag, ah, a4, ai, aj int64
	var ak, al, G, am, an, H, f, g, h, i, a5, ao, ap, a6, aq, ar int64
	var a7, as, at, a8, au, av, bh, bi, bj, bk, bl, bm, bn, bo, s, I int64
	var aw, a9, ax, ba, ay, bb, bc, t, u int64
	bd = m.G0
	b = bd - 96
	m.G0 = b
	aL = 281474976710655
	p = l4 & aL
	j = (l4 ^ l2) & int64(-9223372036854775807-1)
	k = l2 & aL
	aM = int64(uint64(k) >> 32)
	aN = 48
	az = 32767
	aA = base.I32_wrap_i64(int64(uint64(l4)>>(uint(aN)%64))) & az
	aB = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aN)%64))) & az
	if uint32(aB+-32767) < 4294934530 {
		goto l
	}
	if 4294934530 <= uint32(aA+-32767) {
		v = l1
		w = l3
		U = p
		V = k
		W = aM
		K = 0
		goto c
	}
l:
	q = l2 & 9223372036854775807
	aO = 9223090561878065152
	if q == aO {
		goto m
	}
	aC = base.B2i32(uint64(q) < uint64(aO))
n:
	if aC != 0 {
		goto o
	}
	t = l1
	u = l2 | 140737488355328
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	m.G0 = b + 96
	return
d:
	ba = int64(-9223372036854775807 - 1)
	if I == ba {
		goto p
	}
	aK = base.B2i32(uint64(ba) < uint64(I))
q:
	ay = aw + base.I64_extend_i32_u(aK)
	bb = base.I64_extend_i32_u(base.B2i32(ax|(I^int64(-9223372036854775807-1)) == 0)) & ay & 1
	bc = bb + ay
	t = bc
	u = a9 + base.I64_extend_i32_u(base.B2i32(uint64(ay) < uint64(aw))) + base.I64_extend_i32_u(base.B2i32(uint64(bc) < uint64(bb))) | j
	goto b
a:
	t = 0
	u = s
	goto b
c:
	aV = 15
	aW = w << (uint(aV) % 64)
	x = aW & 4294934528
	c = 32
	y = int64(uint64(v) >> (uint(c) % 64))
	aX = x * y
	z = int64(uint64(aW) >> (uint(c) % 64))
	X = 4294967295
	A = v & X
	Y = aX + z*A
	aY = Y << (uint(c) % 64)
	B = aY + x*A
	C = V & X
	aZ = C * x
	Z = aZ + z*y
	a0 = U << (uint(aV) % 64)
	D = (int64(uint64(w)>>49) | a0) & X
	aa = Z + D*A
	ab = aa + (int64(uint64(Y)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(aX)))<<(uint(c)%64))
	E = W | 65536
	a1 = E * x
	ac = a1 + C*z
	F = int64(uint64(a0)>>(uint(c)%64)) | 2147483648
	ad = ac + F*A
	ae = ad + D*y
	a2 = ab + ae<<(uint(c)%64)
	af = base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(aY))) + a2
	aG = aB + aA + K
	a3 = F * y
	ag = a3 + E*z
	ah = ag + D*C
	a4 = D * E
	ai = a4 + F*C
	aj = ah + ai<<(uint(c)%64)
	ak = aj + (base.I64_extend_i32_u(base.B2i32(uint64(Z) < uint64(aZ))) + base.I64_extend_i32_u(base.B2i32(uint64(aa) < uint64(Z))))
	al = ak + (int64(uint64(ae)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(a1)))+base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac)))+base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ad))))<<(uint(c)%64))
	G = al + (base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(aa))) + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(ab))))
	am = base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(a3))) + base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(ag))) + F*E + (base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(a4)))<<(uint(c)%64) | int64(uint64(ai)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj))) + base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(ak))) + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(al)))
	if am&281474976710656 == 0 {
		goto r
	}
	f = af
	g = G
	h = am
	o = aG + -16382
	i = B
s:
	if o <= 32766 {
		goto t
	}
	s = j | 9223090561878065152
	goto a
o:
	r = l4 & 9223372036854775807
	aP = 9223090561878065152
	if r == aP {
		goto u
	}
	aD = base.B2i32(uint64(r) < uint64(aP))
v:
	if aD != 0 {
		goto w
	}
	t = l3
	u = l4 | 140737488355328
	goto b
m:
	aC = base.B2i32(l1 == 0)
	goto n
w:
	if l1|(q^9223090561878065152) != 0 {
		goto x
	}
	if base.B2i32(l3|r == 0) == 0 {
		goto y
	}
	s = 9223231299366420480
	goto a
u:
	aD = base.B2i32(l3 == 0)
	goto v
z:
	T = 0
	if base.B2i32(l1|q == T) == 0 {
		goto A
	}
	t = T
	u = 9223231299366420480
	goto b
e:
	if 281474976710656 <= uint64(r) {
		v = O
		w = l3
		U = p
		V = P
		W = Q
		K = J
		goto c
	}
	aF = b + 64
	if p != 0 {
		goto B
	}
	aT = base.I64_clz(l3) + 64
C:
	n = (base.I32_wrap_i64(aT) + -15) & 255
	if n <= 63 {
		goto D
	}
	R = 0
	S = l3 << (uint(base.I64_extend_i32_u(n)) % 64)
f:
	*(*int64)(unsafe.Add(a, uint32(aF))) = R
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	v = O
	w = bg
	U = bf
	V = P
	W = Q
	K = J - n + 1
	goto c
E:
	aE = b + 80
	if k != 0 {
		goto F
	}
	aQ = base.I64_clz(l1) + 64
G:
	l = (base.I32_wrap_i64(aQ) + -15) & 255
	if l <= 63 {
		goto H
	}
	L = 0
	N = l1 << (uint(base.I64_extend_i32_u(l)) % 64)
g:
	*(*int64)(unsafe.Add(a, uint32(aE))) = L
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	be = *(*int64)(unsafe.Add(a, uint32(b)+80))
	O = be
	P = aS
	Q = int64(uint64(aS) >> 32)
	J = 1 - l
	goto e
y:
	s = j | 9223090561878065152
	goto a
x:
	if l3|(r^9223090561878065152) == 0 {
		goto z
	}
	if l1|q == 0 {
		s = j
		goto a
	}
	if l3|r == 0 {
		s = j
		goto a
	}
	if uint64(q) < 281474976710656 {
		goto E
	}
	O = l1
	P = k
	Q = aM
	J = 0
	goto e
F:
	aQ = base.I64_clz(k)
	goto G
H:
	if l == 0 {
		L = l1
		N = k
		goto g
	}
	aR = base.I64_extend_i32_u(l)
	L = l1 << (uint(aR) % 64)
	N = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-l))%64)) | k<<(uint(aR)%64)
	goto g
B:
	aT = base.I64_clz(p)
	goto C
D:
	if n == 0 {
		R = l3
		S = p
		goto f
	}
	aU = base.I64_extend_i32_u(n)
	R = l3 << (uint(aU) % 64)
	S = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-n))%64)) | p<<(uint(aU)%64)
	goto f
A:
	t = T
	u = j | 9223090561878065152
	goto b
r:
	an = 63
	H = 1
	f = int64(uint64(B)>>(uint(an)%64)) | af<<(uint(H)%64)
	g = G<<(uint(H)%64) | int64(uint64(af)>>(uint(an)%64))
	h = am<<(uint(H)%64) | int64(uint64(G)>>(uint(an)%64))
	o = aG + -16383
	i = B << (uint(H) % 64)
	goto s
t:
	if !(o < 1) {
		I = f
		aw = g
		a9 = base.I64_extend_i32_u(o)<<48 | h&281474976710655
		ax = i
		goto d
	}
	d = 1 - o
	if 127 < uint32(d) {
		s = j
		goto a
	}
	aH = b + 48
	e = (o + -1) & 127
	if e <= 63 {
		goto I
	}
	ao = 0
	ap = g << (uint(base.I64_extend_i32_u(e)) % 64)
h:
	*(*int64)(unsafe.Add(a, uint32(aH))) = ao
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = ap
	aI = b + 16
	if d <= 63 {
		goto J
	}
	aq = int64(uint64(f) >> (uint(base.I64_extend_i32_u(d)) % 64))
	ar = 0
i:
	*(*int64)(unsafe.Add(a, uint32(aI))) = aq
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = ar
	aJ = b + 32
	if d <= 63 {
		goto K
	}
	as = int64(uint64(h) >> (uint(base.I64_extend_i32_u(d)) % 64))
	at = 0
j:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = as
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = at
	if e <= 63 {
		goto L
	}
	au = 0
	av = i << (uint(base.I64_extend_i32_u(e)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	I = bl | bm
	aw = bo
	a9 = bn
	ax = bh | bi | base.I64_extend_i32_u(base.B2i32(bj|bk != 0))
	goto d
I:
	if e == 0 {
		ao = g
		ap = h
		goto h
	}
	a5 = base.I64_extend_i32_u(e)
	ao = g << (uint(a5) % 64)
	ap = int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-e))%64)) | h<<(uint(a5)%64)
	goto h
J:
	if d == 0 {
		aq = i
		ar = f
		goto i
	}
	a6 = base.I64_extend_i32_u(d)
	aq = f<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(i)>>(uint(a6)%64))
	ar = int64(uint64(f) >> (uint(a6) % 64))
	goto i
K:
	if d == 0 {
		as = g
		at = h
		goto j
	}
	a7 = base.I64_extend_i32_u(d)
	as = h<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(g)>>(uint(a7)%64))
	at = int64(uint64(h) >> (uint(a7) % 64))
	goto j
L:
	if e == 0 {
		au = i
		av = f
		goto k
	}
	a8 = base.I64_extend_i32_u(e)
	au = i << (uint(a8) % 64)
	av = int64(uint64(i)>>(uint(base.I64_extend_i32_u(0-e))%64)) | f<<(uint(a8)%64)
	goto k
p:
	aK = base.B2i32(ax != 0)
	goto q
}
func Fn1910(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
