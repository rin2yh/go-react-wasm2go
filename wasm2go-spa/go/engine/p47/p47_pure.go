package p47

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p46"
	"unsafe"
)

func Fn35(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, B, C, D, E, F, G, H, I, i, J, K, L, N, O, j int64
	var k, l, n, o, p, P, Q, q, r, R, S, T, s, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, b, ao, ap, t, aq, u, v, g, d, ar, as, at, au, e, av int32
	var aw, f, w, x, y, z, c, ax, A, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS float64
	h = 0
	an = m.G0
	b = an - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	Fn2612(m, b+352, b+272, 88000, 1458152)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	Fn2612(m, b+432, b+256, 69488, 1458224)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	H = *(*int64)(unsafe.Add(a, uint32(b)+440))
	t = b + 320
	aq = 2
	u = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[1]))))
	g = u * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	if uint32(ar) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2]))) = d + v
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(d)>>4)))) = uint8(at)
	e = d
c:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(e)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	f = aw + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	w = e + 16
	x = 2147483647
	if uint32(w) < uint32(x) {
		goto d
	}
	y = x
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+320))
	c = z + base.I32_trunc_sat_f64_u(aR)
	aS = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aS
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aQ
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ax)
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	if A != 0 {
		goto f
	}
	ay = Fn2581(m, 111624)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ay)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	Fn1456(m, b+432, b+240, 1073888, b+224)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	Fn2612(m, b+304, b+208, 88000, 1458296)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	k = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn755(m, b+368, l1, b+192, b+176, b+160, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if aD == 0 {
		goto h
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn1531(m, b+400, b+128, 88040, b+112, 1409552, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = T
	s = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l3))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn2612(m, b+336, b+96, 68440, 1458368)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aG == 0 {
		goto i
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn1531(m, b+432, b+80, 68440, b+64, 1458440, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == 0 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn1531(m, b+432, b+48, 87840, b+32, 1458512, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK == 0 {
		goto k
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn1531(m, b+432, b+16, 4488, b, 1458584, 1)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
		am = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = am
		m.G0 = b + 448
		return
	}
a:
	return
b:
	au = Fn2503(m, v, 7)
	a = m.M
	e = au
	goto c
d:
	y = w
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto g
k:
	Fn2501(m, 42, 67560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 67560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 67560)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, C, b, D, c, E, j, F, k, l, G, H, I, J, n, K int32
	var o, p, L, N, O, P, Q, R, q, r, s, t, S, T, U, V int32
	var W, X, Y, Z, aa int32
	var g, ab, ac, ad, ae, u, v, af, ag, ah, ai, aj, w, ak, al, am int64
	var an, d, e, x, y, ao, ap, aq, ar, as, at, au, av, aw, ax, h int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP int64
	var f, z, i, A, aQ, aR, aS float64
	B = 0
	g = 0
	C = m.G0
	b = C - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	c = D + l1
	E = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2016)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(c)+2008)) = g
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == B {
		goto b
	}
	if uint32(l1) < uint32(j) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	k = int32(uint32(l1) >> 5)
	l = F + k&134217472 + k&224
	ab = *(*int64)(unsafe.Add(a, uint32(l)))
	ac = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if ab&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ac^-1) == 0 {
		goto b
	}
f:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(l1)>>9)))) = uint8(H)
b:
	I = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c)+2056)) = 0
	J = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	if n == J {
		goto c
	}
	if uint32(l1) < uint32(n) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	o = int32(uint32(l1) >> 5)
	p = K + o&134217472 + o&224
	ad = *(*int64)(unsafe.Add(a, uint32(p)))
	ae = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ae^-1) == 0 {
		goto c
	}
g:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>9)))) = uint8(N)
c:
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2048)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+2040)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P == 0 {
		goto h
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	v = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	Fn1139(m, b+368, b+320, b+304, -1554927784)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if ah == 1 {
		q = b + 368
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	Fn1001(m, b+464, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = b + 464
i:
	f = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
k:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	t = 256
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(s | t)
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	Fn1531(m, l0, b+272, 32800, b+t, 1446416, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	if T != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aR
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn2440(m, b+464, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	if an == 0 {
		goto l
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn1531(m, b+384, b+32, 87840, b+16, 1404224, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn2612(m, b+464, b, 87840, 1446488)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	m.G0 = b + 480
	return
l:
	Fn2501(m, 42, 67560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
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
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		r = 0
		goto m
	}
	z = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), z)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto n
	}
	A = i
o:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
m:
	s = r
	goto k
n:
	A = base.F64_add(i, z)
	goto o
d:
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	aS = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aS
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn2612(m, b+432, b+240, 87840, 1404152)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	Fn2440(m, b+464, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, f, s, t, g, u, v, w int32
	var x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, c, d, h, i, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD float64
	j = m.G0
	b = j - 528
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	Fn2612(m, l0, b+352, 87904, 1443608)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	Fn2612(m, b+400, b+336, 68448, 1443680)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	Fn2612(m, b+368, b+320, 4392, 1443752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	Fn52(m, b+512, l1, b+304, b+288, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Fn2612(m, b+384, b+256, 69488, 1443824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	if q != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	f = r + l1
	aC = *(*float64)(unsafe.Add(a, uint32(f)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aC
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	Fn2440(m, b+512, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	if Y != 0 {
		goto d
	}
	Fn2501(m, 42, 67560)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	g = t + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	aD = *(*float64)(unsafe.Add(a, uint32(g)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aD
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn2612(m, b+480, b+240, 87840, 1404152)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn2440(m, b+512, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
d:
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	Fn1531(m, b+432, b+32, 87840, b+16, 1404224, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn2612(m, b+512, b, 87840, 1443896)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 528
	return
}
func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, z, A, an, B, C, ao, ap, D, s, t, k, E, aq, ar int32
	var F, as, G, at, H, I, J, au, av, aw, ax, ay, az, aA, aB, l int32
	var h, aC, e, K, L, aD, n, o, i, aE, aF, c, N, u, aG, aH int32
	var aI, O, aJ, aK, P, j, aL, aM, d, Q, v, aN, aO, aP, R, aQ int32
	var aR, p, aS, S, aT, T, U, aU, aV, aW, aX, aY, V, W, w, X int32
	var Y, aZ, x, a0 int32
	var q, a1, a2, a3, a4, r, a5, a6, a7, a8, Z, aa, a9, ba, bb, bc int64
	var ab, bd, be, bf, bg, bh, ac, bi, bj, ad, f, ae, af, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, ag, g, ah, ai, bt, bu, bv, bw, bx, by int64
	var bz, aj, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, y, bK, bL, ak, al, bM, bN float64
	_, _, _, _, _, _ = an, ap, aq, ax, az, aB
	am = m.G0
	b = am - 368
	m.G0 = b
	z = -1
	A = 0
m:
	if z == 1 {
		J = A
		goto g
	}
	an = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = C
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	if B < ao {
		G = C
		goto h
	}
	ap = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	if D <= s {
		E = s
		goto n
	}
	t = s
o:
	if t != 0 {
		goto p
	}
	k = 8
q:
	if k < D {
		t = k
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = k
	E = k
n:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	F = Fn906(m, ar, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = F
	if F != 0 {
		goto r
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto s
i:
	goto t
a:
	aY = int32(m.ExcTag)
	bD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aY == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	if J != 0 {
		goto w
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn2612(m, b+352, b+72, 68256, 1118816)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	Fn2612(m, b+336, b+56, 68272, 1118888)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	Fn1682(m, l0, b+40, b+24, b+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ay + -1
	m.G0 = b + 368
	return
h:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	H = at + G*164 + -164
	I = b + 236
	if I == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = 0
	goto g
r:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	G = as
	goto h
p:
	k = t << 1
	goto q
x:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aA + -1
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	a9 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	aB = 8
	ba = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	bb = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	l = b + 216
	h = b + 200
	aC = m.G0
	e = aC - 32
	m.G0 = e
	ab = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if ab != 1 {
		goto y
	}
	bd = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(l)))
	bF = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(bd == 1) & base.F64_eq(bE, bF)
d:
	m.G0 = e + 32
	if n != 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	o = base.I32_wrap_i64(ac)
	if o != 33 {
		goto z
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	i = b + 272
	aE = 0
	aF = m.G0
	c = aF - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	bI = *(*float64)(unsafe.Add(a, uint32(b+184)))
	u = N + base.I32_trunc_sat_f64_u(bI)
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG == aE {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aH != 0 {
		goto B
	}
A:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
b:
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	bk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bk
	O = base.I32_wrap_i64(af)
	if O == 33 {
		goto C
	}
	if O != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665034322607079424
j:
	m.G0 = c + 48
	bn = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	aJ = Fn2593(m, b+168, 7576, 6)
	a = m.M
	y = base.F64_convert_i32_s(aJ)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = y
	if base.F64_eq(y, float64(0)) != 0 {
		goto e
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	Fn2612(m, b+352, b+152, 31232, 1118960)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if P != 33 {
		goto F
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	j = b + 256
	aL = 0
	aM = m.G0
	d = aM - 48
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = *(*float64)(unsafe.Add(a, uint32(b+136)))
	v = Q + base.I32_trunc_sat_f64_u(bK)
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if aN == aL {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aO != 0 {
		goto H
	}
G:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
c:
	ai = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	bt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bt
	R = base.I32_wrap_i64(ai)
	if R == 33 {
		goto I
	}
	if R != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
k:
	m.G0 = d + 48
	bw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	aQ = Fn2593(m, b+120, 7560, 8)
	a = m.M
	al = base.F64_convert_i32_s(aQ)
K:
	if base.F64_eq(al, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l1)
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	p = aR + l1
	*(*uint8)(unsafe.Add(a, uint32(p)+2432)) = uint8(ac)
	bM = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(p)+2424)) = bM
	if uint32(o) < 3 {
		goto f
	}
	aS = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if S == aS {
		goto f
	}
	if uint32(l1) < uint32(S) {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	T = int32(uint32(l1) >> 5)
	U = aT + T&134217472 + T&224
	by = *(*int64)(unsafe.Add(a, uint32(U)))
	bz = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if by&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bz^-1) == 0 {
		goto f
	}
L:
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l1)>>9)))) = uint8(aV)
f:
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(p)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	bN = *(*float64)(unsafe.Add(a, uint32(p)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	bA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	Fn2499(m, b+104)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto i
y:
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = base.I32_wrap_i64(ab)
	if L&-129 != 67 {
		goto M
	}
	if K&-129 == 67 {
		be = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = be
		bf = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bf
		bg = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bh
		aD = Fn2594(m, e+16, e)
		a = m.M
		n = aD
		goto d
	}
M:
	if L != K {
		n = 0
		goto d
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l)))
	bH = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(bG) == base.I32_trunc_sat_f64_u(bH))
	goto d
e:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	Fn2499(m, b+88)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
z:
	y = base.F64_convert_i32_u(base.B2i32(2 < uint32(o&-5)) & base.B2i32(o&-129 != 67))
	goto E
B:
	aI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(N+aI)))
	if f == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665051914793123840
	goto j
C:
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bm
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bJ))
	goto j
F:
	if P == 6 {
		goto N
	}
	ak = float64(0)
O:
	al = ak
	goto K
H:
	aP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(Q+aP)))
	if g == 0 {
		ah = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto k
I:
	bu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bv
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bL = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bL))
	goto k
N:
	ak = float64(1)
	goto O
u:
	V = int32(bD)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 236
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 0 {
		goto l
	}
	if X == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if aZ == X {
		goto P
	}
	x = 0
Q:
	if x != 0 {
		goto R
	}
	Fn20(m, w, W)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	z = x
	A = W
	goto m
l:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	x = Y
	goto Q
}
func Fn151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, r, s, t, u, v, w, x, y, h, z, A, B, C, e, D int64
	var E, F, G, H, I, J, K, L, N, O, P, f, Q, R, S, T int64
	var U, V, W, i, j, X, Y, Z, aa, d, ab, ac, k int64
	var ad, b, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as int32
	var at, au, l, n, g, o, p, q float64
	c = 0
	ad = m.G0
	b = ad - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	Fn2612(m, b+336, b+240, 68920, 1321496)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if t != 1 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ne(at, float64(0)) != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn2612(m, b+336, b+224, 106904, 1321568)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if w != 1 {
		goto g
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(au, float64(0)) != 0 {
		goto c
	}
g:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	Fn2612(m, b+320, b+208, 106960, 1321640)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(h+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto c
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 352
	return
a:
	return
i:
	Fn2501(m, 42, 67560)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn2612(m, b+336, b+176, 106888, 1321712)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+336))
	e = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = g
	if 1 < uint64(e+-1) {
		goto j
	}
	o = float64(0)
	if base.F64_gt(g, o)|base.F64_lt(g, o) == 1 {
		goto e
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn2612(m, b+336, b+96, 107016, 1323872)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	if 1 < uint64(f+-1) {
		goto k
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto d
	}
	goto b
h:
	if h == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	ah = Fn2487(m, b+192)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto c
e:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	Fn2612(m, b+304, b+144, 106888, 1323800)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	Fn144(m, b+336, l1, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
j:
	if e == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	aj = Fn2487(m, b+160)
	a = m.M
	if aj == 0 {
		goto f
	}
	goto e
d:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn2612(m, b+304, b+64, 107016, 1323944)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto i
	}
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn1531(m, b+288, b+48, 107016, b+32, 1324016, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn1693(m, b+288, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	if f == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	an = Fn2487(m, b+80)
	a = m.M
	if an == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, c, F, G, H, I, J, K, L, N, O, P, Q, d int32
	var R, e, f, S, T, U, V, g, W, h, i, X, Y, Z, j, aa int32
	var k, l, ab, ac int32
	var ad, n, ae, af, ag, ah, o, p, ai, aj, ak, al, am, q, an, ao int64
	var ap, aq, r, s, ar, as, at, au, av, t, aw, ax, ay, az, u, v int64
	var aA, aB, aC, aD, aE, aF, w, aG, aH, aI, aJ, aK, aL, x, aM, aN int64
	var y, aO, aP, z int64
	var aQ, aR, A, aS, aT, aU, B, aV, aW, aX, C, aY, aZ, a0, a1 float64
	D = m.G0
	b = D - 304
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	c = E + l1
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	aR = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aR
	if n != 1 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
g:
	A = *(*float64)(unsafe.Add(a, uint32(b)+256))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(A, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	aS = *(*float64)(unsafe.Add(a, uint32(c)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aS
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	Fn1685(m, b+288, b+192, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	aT = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	aU = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aU
	if q != 1 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
i:
	B = *(*float64)(unsafe.Add(a, uint32(b)+224))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(B, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = B
	aV = *(*float64)(unsafe.Add(a, uint32(c)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aV
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1920)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn1685(m, b+288, b+128, b+112, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	aW = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aX = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aX
	if t != 1 {
		goto j
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
e:
	C = *(*float64)(unsafe.Add(a, uint32(b)+224))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(C, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = C
	aY = *(*float64)(unsafe.Add(a, uint32(c)+1928))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aY
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1936)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn1685(m, b+288, b+64, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn2612(m, b+272, b+16, 71056, 1413872)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+1896)) = aZ
	w = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto b
	}
	Q = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == Q {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	e = int32(uint32(l1) >> 5)
	f = R + e&134217472 + e&224
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	aH = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aH^-1) == 0 {
		goto b
	}
k:
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(l1)>>9)))) = uint8(T)
b:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn2612(m, b+288, b, 107624, 1413944)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = a0
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto c
	}
	V = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == V {
		goto c
	}
	if uint32(l1) < uint32(g) {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	h = int32(uint32(l1) >> 5)
	i = W + h&134217472 + h&224
	aM = *(*int64)(unsafe.Add(a, uint32(i)))
	aN = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aN^-1) == 0 {
		goto c
	}
l:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(l1)>>9)))) = uint8(Y)
c:
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+1928)) = a1
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1936)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto d
	}
	Z = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == Z {
		goto d
	}
	if uint32(l1) < uint32(j) {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	k = int32(uint32(l1) >> 5)
	l = aa + k&134217472 + k&224
	aO = *(*int64)(unsafe.Add(a, uint32(l)))
	aP = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aP^-1) == 0 {
		goto d
	}
m:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 304
	return
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	Fn989(m, b+256, b+208)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto g
	}
a:
	return
h:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	Fn989(m, b+224, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
j:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn989(m, b+224, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, ag, b, w, o, x, y, z, p, g, ah, ai, aj, ak, d, al int32
	var A, am, B, an, ao, C, D, ap, aq, E, q, r, f, F, ar, as int32
	var G, at, H, au, I, J, c, K, av, aw, ax, L, ay, N, O, s int32
	var h, az, aA, aB, aC, i, aD, aE, j, P, Q, R, S, k, aF, T int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, U, aP, V, aQ, W, X, aR int32
	var aS, aT, aU, aV, aW, aX, aY, Y, Z, t, aa, ab, aZ, u, a0, a1 int32
	var e, a2, a3, a4, a5, a6, a7, a8, ac, a9, ba, bb, l, bc, bd, be int64
	var bf, bg, bh, ad, bi, bj, bk, bl, ae, n, bm, bn, bo, bp, af int64
	var bq, br, bs float64
	_, _, _, _, _ = ao, aq, ar, aK, aM
	v = 0
	ag = m.G0
	b = ag - 400
	m.G0 = b
	w = -1
	o = v
	x = v
g:
	if w == 1 {
		c = o
		K = x
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	y = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[1]))))
	p = y * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	if uint32(ah) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2]))) = g + z
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = 37
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(g)>>4)))) = uint8(aj)
	d = g
i:
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(al+d))) = 0
	A = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	B = am + d + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(A)
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(an+d)+4)) = 1
	ao = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = C + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = D
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	if C < ap {
		H = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d
	aq = 0
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	if E <= q {
		F = q
		goto j
	}
	r = q
k:
	if r != 0 {
		goto l
	}
	f = 8
m:
	if f < E {
		r = f
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f
	F = f
j:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	G = Fn906(m, as, F*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = G
	if G != 0 {
		goto n
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 400
	return
e:
	goto o
a:
	aY = int32(m.ExcTag)
	bp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aY == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if K != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn2612(m, b+376, b+128, 91504, 1148120)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn2612(m, b+360, b+112, 4392, 1148192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	Fn2612(m, b+312, b+96, 90864, 1148264)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+312))
	L = b + 328
	ay = 2
	N = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[1]))))
	s = N * 12
	h = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	if uint32(az) <= uint32(h) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2]))) = h + O
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(h)>>4)))) = uint8(aB)
	i = h
t:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_convert_i32_u(i)
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	j = aE + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	P = i + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto u
	}
	R = Q
v:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	br = *(*float64)(unsafe.Add(a, uint32(b)+328))
	k = S + base.I32_trunc_sat_f64_u(br)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bq
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	if T != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	aG = Fn2581(m, 91552)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+296)) = base.F64_convert_i32_u(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn1456(m, b+280, b+80, 1060136, b+64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
x:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	bc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	be = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn1689(m, b+248, b+48, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aL + -1
	goto e
h:
	ak = Fn2503(m, z, 37)
	a = m.M
	d = ak
	goto i
d:
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	I = au + H*164 + -164
	J = b + 212
	if J == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	c = d
	K = 0
	goto c
n:
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	H = at
	goto d
l:
	f = r << 1
	goto m
y:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aN + -1
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	U = aO + c
	bs = *(*float64)(unsafe.Add(a, _consts[13]))
	*(*float64)(unsafe.Add(a, uint32(U)+8)) = bs
	ad = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	aP = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if V == aP {
		goto b
	}
	if uint32(c) < uint32(V) {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	W = int32(uint32(c) >> 5)
	X = aQ + W&134217472 + W&224
	bi = *(*int64)(unsafe.Add(a, uint32(X)))
	bj = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if bi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bj^-1) == 0 {
		goto b
	}
z:
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(c)>>9)))) = uint8(aS)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	bk = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	Fn2612(m, b+376, b+192, 70976, 1148336)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	aV = Fn2579(m, aU+506, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c
	bm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	bo = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Fn1682(m, b+216, b+176, b+160, b+144)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
s:
	aC = Fn2503(m, O, 7)
	a = m.M
	i = aC
	goto t
u:
	R = P
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(T)
	goto x
p:
	Y = int32(bp)
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = b + 212
	ab = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ab == 0 {
		goto f
	}
	if aa == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aZ == aa {
		goto A
	}
	u = 0
B:
	if u != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+396))
		w = u
		o = a0
		x = Z
		goto g
	}
	Fn20(m, t, Z)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	u = ab
	goto B
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, P, n, g, Q, R, S, T, U, V, W, X, Y, o, Z, aa int64
	var ab, ac, ad, p, q, ae, af, r, s, t, ag, ah, ai, h, aj, ak int64
	var al, am, u, i, j, an, ao, f, ap, k, aq, ar, v int64
	var as, b, at, c, au, av, aw, w, x, y, ax, ay, az, aA, aB, z int32
	var aC, A, B, aD, aE, aF, aG, C, aH, D, E, aI, aJ, aK, F, aL int32
	var G, H, aM, aN, aO, aP int32
	var I, d, J, l, K, aQ, aR, L, N, O, aS float64
	e = 0
	as = m.G0
	b = as - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	c = at + l1
	I = base.F64_convert_i32_u(l1)
	g = n & 4294967295
d:
	if base.I32_wrap_i64(g) != 9 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn1099(m, b+208, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if W == 1 {
		w = b + 208
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Fn1001(m, b+176, b+128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = b + 176
j:
	d = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	if y&32768 == 0 {
		goto m
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aQ
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn244(m, b+176, l1, b+112, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 240
	return
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	if aO != 1 {
		goto b
	}
	aS = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	if base.F64_ne(aS, float64(0)) != 0 {
		goto b
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4617315517961601024
	goto b
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn2612(m, b+176, b+160, 32800, 1371464)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		U = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
		V = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
		goto i
	}
a:
	return
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		x = 0
		goto n
	}
	J = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), J)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto o
	}
	K = l
p:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
n:
	y = x
	goto l
o:
	K = base.F64_add(l, J)
	goto p
m:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn2612(m, b+176, b+80, 4488, 1371536)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l2))) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn2612(m, b+176, b+64, 87824, 1400696)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	aR = *(*float64)(unsafe.Add(a, uint32(c)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aR
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn65(m, b+176, l1, b+48, b+32, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if h != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = L
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto b
	}
	aB = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if z == aB {
		goto f
	}
	if uint32(l1) < uint32(z) {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	A = int32(uint32(l1) >> 5)
	B = aC + A&134217472 + A&224
	aj = *(*int64)(unsafe.Add(a, uint32(B)))
	ak = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ak^-1) == 0 {
		goto f
	}
s:
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l1)>>9)))) = uint8(aE)
f:
	goto b
r:
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn2612(m, b+176, b, 87808, 1400768)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	N = *(*float64)(unsafe.Add(a, uint32(b)+224))
	j = i & 4294967295
	if j != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto u
	}
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = N
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto b
	}
	aG = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C == aG {
		goto g
	}
	if uint32(l1) < uint32(C) {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	D = int32(uint32(l1) >> 5)
	E = aH + D&134217472 + D&224
	an = *(*int64)(unsafe.Add(a, uint32(E)))
	ao = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ao^-1) == 0 {
		goto g
	}
v:
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(l1)>>9)))) = uint8(aJ)
g:
	goto b
u:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(f)
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	O = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	k = f & 4294967295
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	aK = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	if F == aK {
		goto c
	}
	if uint32(l1) < uint32(F) {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	G = int32(uint32(l1) >> 5)
	H = aL + G&134217472 + G&224
	aq = *(*int64)(unsafe.Add(a, uint32(H)))
	ar = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ar^-1) == 0 {
		goto c
	}
w:
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(l1)>>9)))) = uint8(aN)
c:
	if k != 7 {
		g = k
		goto d
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		g = k
		goto d
	}
	goto e
	goto e
}
func Fn274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, y, z, A, B, C, D, E, F, G, i, j, H, I, J, K int64
	var L, N, O, P, Q, R, S, k, l, T, U, n, o, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, p int64
	var an, b, ao, ap, q, aq, r, s, h, e, ar, as, at, au, f, av int32
	var aw, g, t, u, v, w, c, ax, ay, x, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT float64
	d = 0
	an = m.G0
	b = an - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	Fn2612(m, b+416, b+288, 87936, 1419704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch ap {
	case 0:
		goto b
	default:
	case 7:
		goto c
	}
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn1531(m, b+400, b+208, 109744, b+192, 1419848, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn1531(m, b+336, b+176, 109416, b+160, 1419920, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn1531(m, b+336, b+144, 109720, b+128, 1419992, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn1531(m, b+336, b+112, 109760, b+96, 1420064, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1531(m, b+336, b+80, 109432, b+64, 1420136, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn1531(m, b+336, b+48, 109600, b+32, 1420208, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn1531(m, b+384, b+16, 109696, b, 1420280, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 432
	return
a:
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 67560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	aO = *(*float64)(unsafe.Add(a, uint32(l6)))
	aP = *(*float64)(unsafe.Add(a, uint32(l5)))
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	aR = *(*float64)(unsafe.Add(a, uint32(l4)))
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	q = b + 384
	aq = 7
	r = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[1]))))
	h = r * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	if uint32(ar) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2]))) = e + s
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(e)>>4)))) = uint8(at)
	f = e
h:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(f)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	g = aw + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	t = f + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto i
	}
	v = u
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+384))
	c = w + base.I32_trunc_sat_f64_u(aT)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	ax = 263
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(C)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aR
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aQ
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = aP
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aO
	ay = 7
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ay)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	if x != 0 {
		goto k
	}
	az = Fn2581(m, 110440)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(az)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	Fn1456(m, b+336, b+272, 1072520, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if aC == 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	Fn1531(m, b+368, b+240, 87936, b+224, 1419776, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
g:
	au = Fn2503(m, s, 7)
	a = m.M
	f = au
	goto h
i:
	v = t
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto l
}
func Fn278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, h, z, A, B, i, j, d, k, C, D, E, F, G, H, I int64
	var J, K, l, n, L, N, O, P, o, Q, R, p, S, T, U, V int64
	var f, W, X, Y, q, r, s, t, Z, aa, ab, ac, ad, ae, af, ag int64
	var u int64
	var ah, a, ai, e, aj, ak, v, al, am, g, an, ao, ap, aq, ar, as int32
	var at, au, w, av, aw, x, y float64
	c = 0
	ah = m.G0
	a = ah - 560
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	ai = *(*int32)(unsafe.Add(b, _consts[5]))
	e = ai + l1
	at = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = at
	h = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = h
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	B = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = z
	Fn1683(m, a+544, a+320, a+304)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if ak == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if g < 6 {
		goto c
	}
	aw = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aw) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	n = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = n
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	Fn1127(m, a+528, a+192, a+176)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	Q = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	p = 4681191645977247744
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = o
	Fn1168(m, a+464, a+160, a+144)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = V
	Fn1686(m, a+400, a+128, a+112)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	W = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = W
	if 1 < uint64(f+-1) {
		goto h
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+528))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
e:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = a + 560
	return
a:
	return
f:
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 2
	au = *(*float64)(unsafe.Add(b, uint32(a)+544))
	v = base.I32_trunc_sat_f64_u(au)
	if v != 0 {
		goto i
	}
	w = float64(1)
j:
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = w
	if v != 0 {
		goto d
	}
	i = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	k = 7
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d
	C = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = C
	av = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	Fn1369(m, a+480, a+288, a+272, a+256)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = I
	Fn1685(m, a+400, a+240, a+224, a+208)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = K
	goto d
i:
	w = float64(0)
	goto j
c:
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = P
	goto g
b:
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	r = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = r
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = s
	t = 2
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = t
	Z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	Fn279(m, a+400, l1, a+80, a+64, a+48, a+32)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a))) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ag
	Fn1707(m, a+400, a+16, a)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
h:
	if f == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	aq = Fn2487(m, a+96)
	b = m.M
	if aq != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, p, q, r, s, Q, R, t, S, T, U, V, u, W, X int64
	var Y, Z, aa, ab, ac, ad, i, ae, af, ag, ah, ai, aj, v, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au int64
	var av, b, w, c, x, d, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, y, z, aM, aN, aO, A, aP, B, C, aQ int32
	var aR, D, E, F, j, g, aS, aT, aU, aV, f, aW, G, h, H, I int32
	var aX, J, aY, K, L, aZ, a0, a1, k, a2, a3, a4, a5, N, a6, a7 int32
	var a8, a9 int32
	var l, ba, n, bb, bc, O, bd, be, P, bf, bg, bh, bi, bj, bk float64
	e = 0
	av = m.G0
	b = av - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	c = w + l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2896)))
	o = base.I64_extend_i32_u(x)
	p = o & 255
	l = *(*float64)(unsafe.Add(a, uint32(c)+2888))
	if o&127 != 67 {
		z = x
		q = p
		n = l
		goto i
	}
	d = base.I32_trunc_sat_f64_u(l)
	aw = *(*int32)(unsafe.Add(a, _consts[28]))
	if aw != d {
		goto j
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ax
j:
	ay = *(*int32)(unsafe.Add(a, _consts[30]))
	if ay != d {
		goto k
	}
	az = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = az
k:
	aA = *(*int32)(unsafe.Add(a, _consts[32]))
	if aA != d {
		goto l
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = aB
l:
	aC = *(*int32)(unsafe.Add(a, _consts[34]))
	if aC != d {
		goto m
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = aD
m:
	aE = *(*int32)(unsafe.Add(a, _consts[36]))
	if aE != d {
		goto n
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = aF
n:
	aG = *(*int32)(unsafe.Add(a, _consts[38]))
	if aG != d {
		goto o
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = aH
o:
	aI = *(*int32)(unsafe.Add(a, _consts[40]))
	if aI != d {
		goto p
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = aJ
p:
	aK = *(*int32)(unsafe.Add(a, _consts[42]))
	if aK != d {
		goto q
	}
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = aL
q:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2896)))
	ba = *(*float64)(unsafe.Add(a, uint32(c)+2888))
	z = y
	q = base.I64_extend_i32_u(y) & 255
	n = ba
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = n
	if z&255 != 1 {
		goto r
	}
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(c)+2888)) = base.F64_add(n, float64(1))
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2912)))
	if D != 7 {
		k = D
		goto c
	}
	bc = *(*float64)(unsafe.Add(a, uint32(c)+2904))
	if base.I32_trunc_sat_f64_u(bc) != 0 {
		k = 7
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[1]))))
	j = E * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(aS) <= uint32(g) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = g + F
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	aU = 72
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(g)>>4)))) = uint8(aU)
	f = g
t:
	aW = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	h = G + f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	H = f + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, G+H, int32(0), int32(32))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(w+f))) = I
	O = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = O
	*(*float64)(unsafe.Add(a, uint32(c)+2904)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	aX = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(aX)
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	if J == I {
		goto d
	}
	if uint32(l1) < uint32(J) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	K = int32(uint32(l1) >> 5)
	L = aY + K&134217472 + K&224
	U = *(*int64)(unsafe.Add(a, uint32(L)))
	V = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if U&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(V^-1) == 0 {
		goto d
	}
u:
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(l1)>>9)))) = uint8(a0)
d:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2912)))
	k = a1
c:
	bd = *(*float64)(unsafe.Add(a, uint32(c)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bd
	u = base.I64_extend_i32_u(k) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn312(m, b+192, l1, b+128, b+112, b+96)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	be = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = be
	P = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	if i != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn2612(m, b+192, b+64, 87936, 1134296)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
v:
	bf = *(*float64)(unsafe.Add(a, uint32(b)+192))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(b)+200)))
	if base.I32_wrap_i64(ah) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn2612(m, b+240, b+48, 87824, 1134440)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	bg = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bg
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(N) & 255
	if base.I32_wrap_i64(v) != 7 {
		goto w
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto x
	}
w:
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn2612(m, b+208, b+32, 87936, 1134512)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if a7 != 7 {
		goto g
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(bi) != 0 {
		goto g
	}
x:
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	bj = *(*float64)(unsafe.Add(a, uint32(c)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = bj
y:
	if N&255 == 0 {
		goto z
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn1531(m, b+192, b+16, 67832, b, 1134584, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 288
	return
r:
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Fn1004(m, b+192, b+160, b+144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+192))
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+2888)) = bb
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto b
	}
	aO = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if A == aO {
		goto h
	}
	if uint32(l1) < uint32(A) {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	B = int32(uint32(l1) >> 5)
	C = aP + B&134217472 + B&224
	S = *(*int64)(unsafe.Add(a, uint32(C)))
	T = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if S&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(T^-1) == 0 {
		goto h
	}
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(l1)>>9)))) = uint8(aR)
h:
	goto b
a:
	return
s:
	aV = Fn2503(m, F, 72)
	a = m.M
	f = aV
	goto t
e:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn2612(m, b+192, b+80, 4208, 1134368)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto v
z:
	Fn2501(m, 42, 67560)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2784)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	bk = *(*float64)(unsafe.Add(a, uint32(c)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = bk
	goto y
}
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, F, b, c, d, G, e, h, H, t, u, v, I, J, K, L int32
	var N, w, O, P, Q, R, i, S, j, k, l int32
	var f, T, U, V, W, n, o, p, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, x, ai, aj, ak, q, al, am, an, ao, ap, aq, ar, y int64
	var as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, z, A, aE, r, B, C, D, E, g, aF float64
	s = 0
	f = 0
	F = m.G0
	b = F - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if T == 7 {
		goto i
	}
	d = s
j:
	if d == 0 {
		e = s
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = G
k:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	t = c + H
	u = h & 65535
	v = u << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	aD = *(*float64)(unsafe.Add(a, uint32(t+v+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aD
l:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Fn2612(m, b+256, b+208, 82672, 1105856)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	if 1 < uint64(p+-1) {
		goto m
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+304))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto d
	}
e:
	w = c + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1200)))
	aE = *(*float64)(unsafe.Add(a, uint32(w)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn1683(m, b+256, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = q
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l4))) = al
	if 1 < uint64(q+-1) {
		goto n
	}
	r = float64(0)
	B = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(B, r)|base.F64_lt(B, r) == 1 {
		goto f
	}
	g = r
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = g
o:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto p
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto g
	}
	if k&2147483519 == 67 {
		goto g
	}
	aF = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0) != 0 {
		l = j
		goto q
	}
g:
	l = b
q:
	ay = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
r:
	m.G0 = b + 336
	return
i:
	d = base.I32_trunc_sat_f64_u(aC)
	goto j
c:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	Fn1525(m, b+256, b+224, 82336, 1105784)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto l
	}
a:
	return
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn2612(m, b+272, b+176, 82672, 1105928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn1682(m, b+288, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto o
m:
	if p == 0 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	K = Fn2487(m, b+192)
	a = m.M
	if K == 0 {
		goto e
	}
	goto d
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn1683(m, b+240, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(y+-1) {
		goto s
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+240))
	E = float64(0)
	i = base.F64_gt(D, E) | base.F64_lt(D, E)
h:
	g = base.F64_convert_i32_s(i)
	goto b
n:
	C = float64(0)
	if q == 0 {
		g = C
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	P = Fn2487(m, b+80)
	a = m.M
	if P == 0 {
		g = C
		goto b
	}
	goto f
s:
	if base.B2i32(y == 0) != 0 {
		i = 0
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	R = Fn2487(m, b+32)
	a = m.M
	i = R
	goto h
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto r
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, q, b, r, d, e, s, t, u, v, w, x, y, z, A, B int32
	var f, g, h int32
	var c, C, i, D, E, F, G, H, I, j, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB int64
	var k, aC, aD, l, n, o, aE float64
	p = 0
	c = 0
	q = m.G0
	b = q - 496
	m.G0 = b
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
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	d = r + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(e)
	if e == p {
		goto b
	}
	if e != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto b
	}
f:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	aC = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aC
	aD = *(*float64)(unsafe.Add(a, uint32(d)+40))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aD
	if i != 1 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
h:
	l = *(*float64)(unsafe.Add(a, uint32(b)+352))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_add(l, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = l
	if e != 6 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	Fn1507(m, b+336, b+208)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(j+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
d:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn1689(m, b+400, b+80, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
l:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	aE = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0) != 0 {
		h = f
		goto n
	}
e:
	h = b
n:
	ay = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
o:
	m.G0 = b + 496
	return
b:
	Fn2501(m, 42, 68376)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	Fn989(m, b+352, b+320)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto h
	}
a:
	return
i:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	Fn2612(m, b+368, b+304, 67040, 1466936)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn2439(m, b+416, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	Fn2612(m, b+384, b+176, 67040, 1079432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn2439(m, b+400, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
j:
	if j == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	u = Fn2487(m, b+192)
	a = m.M
	if u == 0 {
		goto d
	}
	goto c
m:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto o
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, o, x, y, z, A, B, C, D, p, E, F, G, H, I, J int64
	var d, K, j, q, L, N, k, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, r int64
	var ai, b, l, g, aj, s, h, i, ak, al, am, an, ao, t, e, ap int32
	var aq, ar, u, as, at, au, av, aw int32
	var ax, ay, c, az, aA, aB, v, aC, n, w float64
	_ = ak
	f = 0
	ai = m.G0
	b = ai - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	g = l + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+816)))
	ax = *(*float64)(unsafe.Add(a, uint32(g)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	Fn1685(m, b+304, b+224, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = base.I32_trunc_sat_f64_u(ay)
	h = l + s
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ak = base.B2i32(i != 72)
	c = float64(0)
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	if i != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(al)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if E != p {
		goto k
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_lt(c, az) != 0 {
		goto d
	}
l:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 320
	return
a:
	return
i:
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn1690(m, b+288, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto j
d:
	J = int64(*(*uint8)(unsafe.Add(a, uint32(g)+832)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	aA = *(*float64)(unsafe.Add(a, uint32(g)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aA
	if i != 72 {
		goto m
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto e
	}
	e = base.I32_trunc_sat_f64_u(c)
n:
	if 2147483646 < uint32(e) {
		goto f
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ap) <= uint32(e) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aq) <= uint32(e) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+ar+e<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto o
	}
	k = 1
	n = base.F64_reinterpret_i64(d)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = n
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1707(m, b+304, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = w
	c = w
	goto h
k:
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	an = Fn2606(m, b+160, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != -1 {
		goto l
	}
	goto d
m:
	if i&-129 != 67 {
		goto p
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn1086(m, b+304, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	goto c
e:
	if base.F64_gt(c, float64(0)) != 0 {
		goto q
	}
	t = 0
r:
	e = t
	goto n
q:
	t = -1
	goto r
f:
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn1683(m, b+256, b+64, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(s)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn1583(m, b+304, b+32, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = N
	n = aC
	goto g
o:
	if d&4398046511104 == 0 {
		goto s
	}
	u = b + 304
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+304))
	j = K
	v = aB
t:
	if base.I32_wrap_i64(j) != 0 {
		k = j
		n = v
		goto g
	}
	goto b
s:
	j = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto t
p:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn1683(m, b+304, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	goto c
}
func Fn540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, t, Y, Z, aa, ab, ac, ad, ae, af, u, ag, v, ah, ai, w int64
	var aj, ak, al, x, am, an, ao, ap int64
	var aq, b, ar, c, as, at, y, z, A, l, au, i, j, av, B, C int32
	var D, E, F, G, aw, ax, H, ay, I, J, az, aA, aB, aC, aD, aE int32
	var aF, aG, K, L, N, aH int32
	var aI, k, O, aJ, d, P, n, Q, o, R, p, aK, e, S, q, T float64
	var g, U, r, V, aL, aM, h, W, s, X, aN float64
	f = 0
	aq = m.G0
	b = aq - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	c = ar + l1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	if as != 1 {
		goto b
	}
	aI = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	if base.F64_ne(aI, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = k
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	O = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = O
	if t == 1 {
		d = O
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn1001(m, b+240, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = aJ
d:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	A = z & 536870912
	if A != 0 {
		goto g
	}
	i = int32(uint32(A)>>29) ^ 1
c:
	if i == 0 {
		goto h
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(j)
	if j == 1 {
		e = p
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn1001(m, b+240, b+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aK
i:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
k:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint8(D)
	E = C << (uint(D) % 32)
	g = base.F64_convert_i32_s(E)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = g
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		G = E
		goto l
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		F = 0
		goto m
	}
	U = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto n
	}
	V = r
o:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
m:
	G = F
l:
	if G&3932160 != 0 {
		goto p
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = 4688247212092686336
p:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+3472)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+3464)) = p
	if uint32(j) < 3 {
		goto b
	}
	ax = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	if H == ax {
		goto b
	}
	if uint32(l1) < uint32(H) {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	I = int32(uint32(l1) >> 5)
	J = ay + I&134217472 + I&224
	ae = *(*int64)(unsafe.Add(a, uint32(J)))
	af = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(af^-1) == 0 {
		goto b
	}
q:
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(l1)>>9)))) = uint8(aA)
b:
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	aL = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn2612(m, b+208, b+80, 69792, 1263752)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch aD {
	case 0:
		goto r
	default:
	case 7:
		goto s
	}
t:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	w = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn1139(m, b+192, b+64, b+48, -1554927784)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if aj == 1 {
		K = b + 192
		goto u
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn1001(m, b+240, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = b + 240
u:
	h = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
w:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(N | 32)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn1531(m, b+224, b+16, 32800, b, 1263824, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
x:
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aN = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 256
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		y = 0
		goto y
	}
	P = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), P)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto z
	}
	Q = n
A:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
y:
	z = y
	goto f
z:
	Q = base.F64_add(n, P)
	goto A
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	o = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(l) & 255
	if !(1 < uint32((l+-1)&255)) {
		R = float64(0)
		i = base.F64_gt(o, R) | base.F64_lt(o, R)
		goto c
	}
	if l&255 == 0 {
		i = 0
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	au = Fn2487(m, b+112)
	a = m.M
	i = au
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3472)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(c)+3464)) = 4737786807993761792
	goto b
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		B = 0
		goto B
	}
	S = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), S)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto C
	}
	T = q
D:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
B:
	C = B
	goto k
C:
	T = base.F64_add(q, S)
	goto D
n:
	V = base.F64_add(r, U)
	goto o
s:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto x
	}
	goto t
r:
	Fn2501(m, 42, 67560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		L = 0
		goto E
	}
	W = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), W)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto F
	}
	X = s
G:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
E:
	N = L
	goto w
F:
	X = base.F64_add(s, W)
	goto G
}
func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ak, b, x, c, d, al, k, r, am, y, z, A, B, an, C, ao int32
	var D, E, ap, aq, ar, F, e, as, l, s, at, G, H, I, J, au int32
	var K, av, L, N, aw, ax, ay, n, t, O, f, az, o, u, aA, P int32
	var Q, R, S, aB, T, aC, U, V, aD, aE, aF, aG, W, g, aH, p int32
	var v, aI, X, Y, Z, aa, aJ, ab, aK, ac, ad, aL, aM, aN, aO, aP int32
	var w, aQ, ae, aR, aS, aT, aU, aV, aW, aX, af, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, h, bb, bc, bd, i, be, bf, bg int64
	var bh, bi, bj, bk, bl, ag int64
	var bm, bn, bo, bp, ah, bq, ai, j, aj, br, q float64
	ak = m.G0
	b = ak - 192
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(w) == 0 {
		goto l
	}
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 7 {
		goto m
	}
	d = x
n:
	if d == 0 {
		k = x
		goto o
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = al
o:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[48])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + am
	z = r & 65535
	A = 3
	B = z << (uint(A) % 32)
	bn = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(y+B+r&65528)+8)) = bn
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(A) {
		goto a
	}
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C == an {
		goto a
	}
	if uint32(d) < uint32(C) {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	D = int32(uint32(d) >> 5)
	E = ao + D&134217472 + D&224
	aR = *(*int64)(unsafe.Add(a, uint32(E)))
	aS = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aS^-1) == 0 {
		goto a
	}
p:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>9)))) = uint8(aq)
a:
	F = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aX == 7 {
		goto q
	}
	e = F
r:
	if e == 0 {
		l = F
		goto s
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = as
s:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[49])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	G = c + at
	H = s & 65535
	I = 3
	J = H << (uint(I) % 32)
	bp = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(G+J+s&65528)+8)) = bp
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < uint32(I) {
		goto b
	}
	au = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if K == au {
		goto b
	}
	if uint32(e) < uint32(K) {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	L = int32(uint32(e) >> 5)
	N = av + L&134217472 + L&224
	aY = *(*int64)(unsafe.Add(a, uint32(N)))
	aZ = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if aY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aZ^-1) == 0 {
		goto b
	}
t:
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(e)>>9)))) = uint8(ax)
b:
	n = c + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	ah = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(t) & 255
	O = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 7 {
		goto u
	}
	f = O
v:
	if f == 0 {
		o = O
		goto w
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = az
w:
	if o == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[50])))
	if int32(uint32(u)>>16) != o {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	P = c + aA
	Q = u & 65535
	R = 3
	S = Q << (uint(R) % 32)
	*(*float64)(unsafe.Add(a, uint32(P+S+u&65528)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(t)
	if uint32(t&255) < uint32(R) {
		goto c
	}
	aB = 0
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	if T == aB {
		goto c
	}
	if uint32(f) < uint32(T) {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	U = int32(uint32(f) >> 5)
	V = aC + U&134217472 + U&224
	a5 = *(*int64)(unsafe.Add(a, uint32(V)))
	a6 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if a5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(a6^-1) == 0 {
		goto c
	}
x:
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(f)>>9)))) = uint8(aE)
c:
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	if 1 < uint64(h+-1) {
		goto y
	}
	aj = float64(0)
	if base.F64_gt(j, aj)|base.F64_lt(j, aj) != 1 {
		goto f
	}
	i = h
	q = j
j:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ai
	W = 0
	if w == 7 {
		goto z
	}
	g = W
A:
	if g == 0 {
		p = W
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = aH
B:
	if p == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[51])))
	if int32(uint32(v)>>16) != p {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	X = c + aI
	Y = v & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	*(*float64)(unsafe.Add(a, uint32(X+aa+v&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(Z) {
		goto d
	}
	aJ = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab == aJ {
		goto d
	}
	if uint32(g) < uint32(ab) {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = int32(uint32(g) >> 5)
	ad = aK + ac&134217472 + ac&224
	be = *(*int64)(unsafe.Add(a, uint32(ad)))
	bf = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if be&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bf^-1) == 0 {
		goto d
	}
C:
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(g)>>9)))) = uint8(aM)
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto D
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
E:
	m.G0 = b + 192
	return
l:
	Fn2501(m, 42, 67560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = base.I32_trunc_sat_f64_u(bm)
	goto n
g:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	Fn1531(m, b+176, b+128, 67544, b+112, 1074752, 1)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		goto a
	}
e:
	return
q:
	e = base.I32_trunc_sat_f64_u(bo)
	goto r
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	Fn1531(m, b+176, b+96, 67600, b+80, 1074824, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	goto b
u:
	f = base.I32_trunc_sat_f64_u(bq)
	goto v
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn1531(m, b+176, b+64, 67616, b+48, 1074896, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	goto c
f:
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	br = *(*float64)(unsafe.Add(a, uint32(n)+40))
	i = bd
	q = br
	goto j
y:
	if h == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	aG = Fn2487(m, b+32)
	a = m.M
	if aG != 0 {
		i = h
		q = j
		goto j
	}
	goto f
z:
	g = base.I32_trunc_sat_f64_u(ai)
	goto A
k:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn1531(m, b+176, b+16, 67624, b, 1074968, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	goto d
D:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto E
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ak, b, x, c, d, al, k, r, am, y, z, A, B, an, C, ao int32
	var D, E, ap, aq, ar, F, e, as, l, s, at, G, H, I, J, au int32
	var K, av, L, N, aw, ax, ay, n, t, O, f, az, o, u, aA, P int32
	var Q, R, S, aB, T, aC, U, V, aD, aE, aF, aG, W, g, aH, p int32
	var v, aI, X, Y, Z, aa, aJ, ab, aK, ac, ad, aL, aM, aN, aO, aP int32
	var w, aQ, ae, aR, aS, aT, aU, aV, aW, aX, af, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, h, bb, bc, bd, i, be, bf, bg int64
	var bh, bi, bj, bk, bl, ag int64
	var bm, bn, bo, bp, ah, bq, ai, j, aj, br, q float64
	ak = m.G0
	b = ak - 192
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(w) == 0 {
		goto l
	}
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 7 {
		goto m
	}
	d = x
n:
	if d == 0 {
		k = x
		goto o
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = al
o:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[52])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + am
	z = r & 65535
	A = 3
	B = z << (uint(A) % 32)
	bn = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(y+B+r&65528)+8)) = bn
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(A) {
		goto a
	}
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C == an {
		goto a
	}
	if uint32(d) < uint32(C) {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	D = int32(uint32(d) >> 5)
	E = ao + D&134217472 + D&224
	aR = *(*int64)(unsafe.Add(a, uint32(E)))
	aS = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aS^-1) == 0 {
		goto a
	}
p:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>9)))) = uint8(aq)
a:
	F = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aX == 7 {
		goto q
	}
	e = F
r:
	if e == 0 {
		l = F
		goto s
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = as
s:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[53])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	G = c + at
	H = s & 65535
	I = 3
	J = H << (uint(I) % 32)
	bp = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(G+J+s&65528)+8)) = bp
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < uint32(I) {
		goto b
	}
	au = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if K == au {
		goto b
	}
	if uint32(e) < uint32(K) {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	L = int32(uint32(e) >> 5)
	N = av + L&134217472 + L&224
	aY = *(*int64)(unsafe.Add(a, uint32(N)))
	aZ = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if aY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aZ^-1) == 0 {
		goto b
	}
t:
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(e)>>9)))) = uint8(ax)
b:
	n = c + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	ah = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(t) & 255
	O = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 7 {
		goto u
	}
	f = O
v:
	if f == 0 {
		o = O
		goto w
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = az
w:
	if o == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[54])))
	if int32(uint32(u)>>16) != o {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	P = c + aA
	Q = u & 65535
	R = 3
	S = Q << (uint(R) % 32)
	*(*float64)(unsafe.Add(a, uint32(P+S+u&65528)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(t)
	if uint32(t&255) < uint32(R) {
		goto c
	}
	aB = 0
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	if T == aB {
		goto c
	}
	if uint32(f) < uint32(T) {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	U = int32(uint32(f) >> 5)
	V = aC + U&134217472 + U&224
	a5 = *(*int64)(unsafe.Add(a, uint32(V)))
	a6 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if a5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(a6^-1) == 0 {
		goto c
	}
x:
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(f)>>9)))) = uint8(aE)
c:
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	if 1 < uint64(h+-1) {
		goto y
	}
	aj = float64(0)
	if base.F64_gt(j, aj)|base.F64_lt(j, aj) != 1 {
		goto f
	}
	i = h
	q = j
j:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ai
	W = 0
	if w == 7 {
		goto z
	}
	g = W
A:
	if g == 0 {
		p = W
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = aH
B:
	if p == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[55])))
	if int32(uint32(v)>>16) != p {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	X = c + aI
	Y = v & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	*(*float64)(unsafe.Add(a, uint32(X+aa+v&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(Z) {
		goto d
	}
	aJ = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab == aJ {
		goto d
	}
	if uint32(g) < uint32(ab) {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = int32(uint32(g) >> 5)
	ad = aK + ac&134217472 + ac&224
	be = *(*int64)(unsafe.Add(a, uint32(ad)))
	bf = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if be&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bf^-1) == 0 {
		goto d
	}
C:
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(g)>>9)))) = uint8(aM)
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto D
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
E:
	m.G0 = b + 192
	return
l:
	Fn2501(m, 42, 67560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = base.I32_trunc_sat_f64_u(bm)
	goto n
g:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	Fn1531(m, b+176, b+128, 67544, b+112, 1075544, 1)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		goto a
	}
e:
	return
q:
	e = base.I32_trunc_sat_f64_u(bo)
	goto r
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	Fn1531(m, b+176, b+96, 67600, b+80, 1075616, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	goto b
u:
	f = base.I32_trunc_sat_f64_u(bq)
	goto v
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn1531(m, b+176, b+64, 67616, b+48, 1075688, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	goto c
f:
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	br = *(*float64)(unsafe.Add(a, uint32(n)+40))
	i = bd
	q = br
	goto j
y:
	if h == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	aG = Fn2487(m, b+32)
	a = m.M
	if aG != 0 {
		i = h
		q = j
		goto j
	}
	goto f
z:
	g = base.I32_trunc_sat_f64_u(ai)
	goto A
k:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn1531(m, b+176, b+16, 67624, b, 1075760, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	goto d
D:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto E
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, b, u, v, Y, Z, aa, ab, w, j, ac, ad, ae, x, y, af int32
	var ag, z, k, l, e, A, ah, ai, B, aj, C, ak, D, E, F, al int32
	var am, an, ao, ap, aq, ar, as, at, G, H, n, f, au, av, aw, ax int32
	var c, I, ay, g, az, aA, aB, aC, aD, o, p, q, aE, J, K, r int32
	var L, N, aF, s, aG int32
	var d, aH, O, h, aI, aJ, aK, aL, P, Q, i, aM, aN, R, S, T int64
	var U, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, V, t, W, bc float64
	_, _, _, _, _ = ae, ag, ah, am, ap
	X = m.G0
	b = X - 464
	m.G0 = b
	u = -1
	v = 0
j:
	if u == 1 {
		F = v
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	Fn631(m, b+432, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Z != 0 {
		goto d
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto d
	}
	V = float64(0)
	O = 7
k:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l5))) = V
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	Fn1693(m, b+416, b+232, b+216)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	w = ab + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2800)))
	t = *(*float64)(unsafe.Add(a, uint32(w)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto l
	}
	W = float64(0)
	if base.F64_gt(t, W)|base.F64_lt(t, W) == 1 {
		goto e
	}
b:
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	at = 2
	G = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[1]))))
	n = G * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(au) <= uint32(f) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = f + H
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(f)>>4)))) = uint8(aw)
	c = f
n:
	I = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	g = ay + c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn2575(m, c, 0, b+88)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	Fn2575(m, c, 1, b+72)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(c)
	if aS != 0 {
		goto o
	}
	Fn2501(m, 42, 67560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 464
	return
q:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto f
a:
	aE = int32(m.ExcTag)
	a7 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aE == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
o:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	Fn1531(m, b+256, b+56, 87936, b+40, 1136024, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto q
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	o = b + 24
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bc) != 0) != 0 {
		q = o
		goto t
	}
g:
	q = b + 8
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto f
c:
	if F != 0 {
		goto u
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	Fn1693(m, b+304, b+136, b+120)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = an + -1
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn629(m, b+272, l1, b+104)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bb = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = bb
	O = aH
	goto k
e:
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	Fn629(m, b+336, l1, b+184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = y
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	if x < af {
		C = y
		goto h
	}
	ag = 0
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	if z <= k {
		A = k
		goto v
	}
	l = k
w:
	if l != 0 {
		goto x
	}
	e = 8
y:
	if e < z {
		l = e
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	A = e
v:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	B = Fn906(m, ai, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = B
	if B != 0 {
		goto z
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if j&255 == 0 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	ac = Fn2487(m, b+200)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto e
h:
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	D = ak + C*164 + -164
	E = b + 252
	if E == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	F = 0
	goto c
z:
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	C = aj
	goto h
x:
	e = l << 1
	goto y
A:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aq + -1
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	aO = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn629(m, b+272, l1, b+168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn2499(m, b+152)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto p
m:
	ax = Fn2503(m, H, 72)
	a = m.M
	c = ax
	goto n
r:
	J = int32(a7)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 252
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if N == 0 {
		goto i
	}
	if L == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if aF == L {
		goto B
	}
	s = 0
C:
	if s != 0 {
		goto D
	}
	Fn20(m, r, K)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	u = s
	v = K
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	s = N
	goto C
}
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, j, A, B, k, C, D, E, F, l, n, o, G, H, I, J int64
	var K, L, N, p, q, r, s, O, P, Q, R, S, T, U, t, u int64
	var v, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an int64
	var ao, b, ap, w, d, aq, ar, as, at, au, av, e, aw, f, x, ax int32
	var ay, az, aA, aB, g, h, i, aC int32
	var aD, y, z, aE, aF, aG, aH, aI float64
	c = 0
	ao = m.G0
	b = ao - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	Fn631(m, b+512, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	d = w + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3280)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	aD = *(*float64)(unsafe.Add(a, uint32(d)+3272))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aD
	if j != 6 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	Fn1507(m, b+400, b+224)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(k+-1) {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+400))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto b
	}
c:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	aH = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aH
	av = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	e = Fn2481(m, av, 72)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = w + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn2575(m, e, x, b+112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(e)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	V = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn1138(m, b+464, b+96, b+80, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if az == 0 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1531(m, b+320, b+48, 87936, b+32, 1271816, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto d
	}
	if h&2147483519 == 67 {
		goto d
	}
	aI = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0) != 0 {
		i = g
		goto k
	}
d:
	i = b
k:
	ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
l:
	m.G0 = b + 528
	return
a:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	Fn2612(m, b+416, b+304, 69336, 1476440)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aF
	p = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aG = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aG
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	Fn1689(m, b+480, b+288, b+272, b+256, b+240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	Fn2612(m, b+448, b+192, 69336, 1271744)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aE
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn1689(m, b+464, b+176, b+160, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
f:
	if k == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	aq = Fn2487(m, b+208)
	a = m.M
	if aq == 0 {
		goto c
	}
	goto b
i:
	Fn2501(m, 42, 67560)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto l
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, G, H, o, i, I, J, K, L, N, O, P, p, q, Q, R int64
	var S, T, r, s, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var t int64
	var ag, b, ah, ai, aj, ak, al, am, an, ao, u, ap, aq, ar, as, at int32
	var v, j, c, w, au, k, l, e, x, y, f, z, A, g, B, C float64
	var n, D, E, h, F float64
	d = 0
	ag = m.G0
	b = ag - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn2612(m, b+224, b+208, 97008, 1375136)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+224))
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	j = v
	i = o
	c = float64(0)
e:
	if 1 < uint64(i+-1) {
		goto f
	}
	w = float64(0)
	if base.F64_gt(j, w)|base.F64_lt(j, w) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 272
	return
a:
	return
c:
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn2612(m, b+224, b+176, 72672, 1375208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if N != 1 {
		h = c
		goto b
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(au, float64(8)) != 0 {
		h = c
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Fn2612(m, b+240, b+160, 73896, 1375280)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	al = Fn2593(m, b+144, 94040, 2)
	a = m.M
	if al != 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	am = Fn2593(m, b+128, 94048, 2)
	a = m.M
	if am == 0 {
		goto i
	}
h:
	if base.F64_ne(c, float64(0)) != 0 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn2612(m, b+224, b+112, 97008, 1375352)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Fn638(m, l0, b+96)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto g
f:
	if i == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	ai = Fn2487(m, b+192)
	a = m.M
	if ai == 0 {
		goto d
	}
	goto c
b:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn2612(m, b+224, b, 97008, 1375424)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+224))
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l2))) = F
	j = F
	i = t
	c = h
	goto e
i:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	u = Fn2593(m, b+80, 68368, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	if u != 0 {
		goto k
	}
	k = float64(1)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	if u != 0 {
		e = k
		goto m
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	ap = Fn2593(m, b+64, 94008, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	if ap != 0 {
		goto n
	}
	l = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	e = l
m:
	x = float64(0)
	if base.F64_gt(e, x)|base.F64_lt(e, x) != 1 {
		f = e
		goto p
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aq = Fn2593(m, b+48, 94016, 2)
	a = m.M
	if aq != 0 {
		goto q
	}
	y = float64(1)
r:
	f = y
p:
	z = float64(0)
	if base.F64_gt(f, z)|base.F64_lt(f, z) != 1 {
		g = f
		goto s
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ar = Fn2593(m, b+32, 94024, 2)
	a = m.M
	if ar != 0 {
		goto t
	}
	A = float64(1)
u:
	g = A
s:
	B = float64(0)
	if base.F64_gt(g, B)|base.F64_lt(g, B) != 1 {
		n = g
		goto v
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	as = Fn2593(m, b+16, 94032, 1)
	a = m.M
	if as != 0 {
		goto w
	}
	C = float64(1)
x:
	n = C
v:
	D = float64(0)
	if base.F64_gt(n, D)|base.F64_lt(n, D) != 0 {
		goto y
	}
	E = base.F64_add(c, float64(1))
z:
	h = E
	goto b
j:
	h = base.F64_add(c, float64(-1))
	goto b
k:
	k = float64(0)
	goto l
n:
	l = float64(0)
	goto o
q:
	y = float64(0)
	goto r
t:
	A = float64(0)
	goto u
w:
	C = float64(0)
	goto x
y:
	E = c
	goto z
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, at, au, av, aw, z, ax, ay, A, az, aA, aB, B, aC, aD, C int64
	var aE, aF, aG, aH, l, aI, aJ, aK, aL, aM, aN, D, E, n, aO, aP int64
	var aQ, aR, aS, aT int64
	var aU, b, c, F, G, w, o, aV, aW, aX, aY, e, aZ, H, a0, I int32
	var a1, f, i, p, a2, J, K, x, q, a3, a4, a5, a6, j, a7, L int32
	var r, N, O, a8, P, a9, Q, R, ba, bb, bc, bd, S, be, T, U int32
	var bf, bg, bh, V, bi, h, bj, W, bk, X, bl, Y, Z, bm, bn, k int32
	var bo, bp, bq, aa, br, ab, ac, y, s, bs, bt, bu, bv, t, bw, bx int32
	var u, ad, ae, af, g, by, bz, bA, ag, bB, bC, bD, ah, bE, ai, bF int32
	var aj, ak, bG, bH, bI, v, bJ, bK, bL, al, am, bM, bN, bO, an, bP int32
	var bQ, ao, bR, ap, aq, bS, bT, ar, as float64
	d = 0
	aU = m.G0
	b = aU - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[1]))))
	w = F * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	if uint32(aV) <= uint32(o) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2]))) = o + G
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = 37
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(o)>>4)))) = uint8(aX)
	e = o
h:
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aZ+e))) = l1
	H = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	I = a0 + e + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(H)
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(a1+e)+4)) = 1
	f = c + e
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	p = c + i
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2224)))
	if a2 != 7 {
		goto b
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(p)+2216))
	if base.I32_trunc_sat_f64_u(bQ) != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[1]))))
	x = J * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	if uint32(a3) <= uint32(q) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))) = q + K
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = 72
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(q)>>4)))) = uint8(a5)
	j = q
j:
	a7 = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	r = L + j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	N = j + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, L+N, int32(0), int32(32))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c+j))) = O
	ao = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(p)+2216)) = ao
	a8 = 72
	*(*uint8)(unsafe.Add(a, uint32(p)+2224)) = uint8(a8)
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if P == O {
		goto d
	}
	if uint32(i) < uint32(P) {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = int32(uint32(i) >> 5)
	R = a9 + Q&134217472 + Q&224
	at = *(*int64)(unsafe.Add(a, uint32(R)))
	au = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(au^-1) == 0 {
		goto d
	}
k:
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(i)>>9)))) = uint8(bb)
d:
	bc = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bc)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ao
	bd = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if S == bd {
		goto e
	}
	if uint32(e) < uint32(S) {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	T = int32(uint32(e) >> 5)
	U = be + T&134217472 + T&224
	av = *(*int64)(unsafe.Add(a, uint32(U)))
	aw = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aw^-1) == 0 {
		goto e
	}
l:
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(e)>>9)))) = uint8(bg)
e:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	V = c + bh
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+2240)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(V)+2232)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn686(m, b+272, h)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	W = c + h
	bR = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(W)+2248)) = bR
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(W)+2256)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto c
	}
	bk = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	if X == bk {
		goto c
	}
	if uint32(h) < uint32(X) {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = int32(uint32(h) >> 5)
	Z = bl + Y&134217472 + Y&224
	ax = *(*int64)(unsafe.Add(a, uint32(Z)))
	ay = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(ay^-1) == 0 {
		goto c
	}
m:
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(h)>>9)))) = uint8(bn)
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, _consts[19]))
	bp = Fn2579(m, bo+327, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	ap = base.F64_convert_i32_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ap
	aa = b + 256
	br = 3
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[1]))))
	y = ab * 12
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if uint32(bs) <= uint32(s) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))) = s + ac
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(s)>>4)))) = uint8(bu)
	t = s
o:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(t)
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	u = bx + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(br)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	ad = t + 16
	ae = 2147483647
	if uint32(ad) < uint32(ae) {
		goto p
	}
	af = ae
q:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	aq = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = c + base.I32_trunc_sat_f64_u(aq)
	by = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(by)
	bz = 1536
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bz)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4679450569314664448
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ap
	bA = 3
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bA)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if ag != 0 {
		goto r
	}
	bB = Fn2581(m, 87680)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(bB)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	Fn1456(m, b+288, b+160, 1058120, b+144)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
s:
	ah = c + k
	*(*float64)(unsafe.Add(a, uint32(ah)+2264)) = aq
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(ah)+2272)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto b
	}
	bE = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	if ai == bE {
		goto b
	}
	if uint32(k) < uint32(ai) {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = int32(uint32(k) >> 5)
	ak = bF + aj&134217472 + aj&224
	aC = *(*int64)(unsafe.Add(a, uint32(ak)))
	aD = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if aC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(aD^-1) == 0 {
		goto b
	}
t:
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(k)>>9)))) = uint8(bH)
b:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	v = c + bI
	bS = *(*float64)(unsafe.Add(a, uint32(v)+2232))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(v)+2240)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bS
	if C != 1 {
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
v:
	bT = *(*float64)(unsafe.Add(a, uint32(b)+176))
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+2240)) = uint8(bK)
	*(*float64)(unsafe.Add(a, uint32(v)+2232)) = base.F64_add(bT, float64(1))
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL != 32 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = c + al
	l = int64(*(*uint8)(unsafe.Add(a, uint32(am)+2288)))
	ar = *(*float64)(unsafe.Add(a, uint32(am)+2280))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn1421(m, b+288, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
f:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = b + 304
	return
g:
	aY = Fn2503(m, G, 37)
	a = m.M
	e = aY
	goto h
i:
	a6 = Fn2503(m, K, 72)
	a = m.M
	j = a6
	goto j
a:
	return
n:
	bv = Fn2503(m, ac, 7)
	a = m.M
	t = bv
	goto o
p:
	af = ad
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ag)
	goto s
u:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	Fn989(m, b+176, b+128)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto v
w:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn2612(m, b+272, b+112, 31232, 1468160)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	an = c + bO
	as = *(*float64)(unsafe.Add(a, uint32(an)+2280))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	n = int64(*(*uint8)(unsafe.Add(a, uint32(an)+2288)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	aR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn1689(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, R, b, r, s, t, u, v, S, j, T, h, k, l, U, V int32
	var w, x, W, X, y, n, o, f, z, Y, Z, A, aa, B, ab, C int32
	var D, c, d, e, E, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, F, G, p, H, I, ao, q, ap, aq, ar, as, at int32
	var J, K, au, av, aw, L, ax, ay, az, aA, aB, aC, i, aD, aE, aF int64
	var aG, N, O, P, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, Q int64
	var aS, aT, aU float64
	_, _, _, _ = X, Y, af, ah
	g = 0
	R = m.G0
	b = R - 304
	m.G0 = b
	r = -1
	s = g
	t = g
	u = g
	v = g
g:
	if r == 1 {
		c = s
		d = t
		e = u
		E = v
		goto c
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = S
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	j = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	h = T + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(h)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	aS = *(*float64)(unsafe.Add(a, uint32(h)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aS
	k = h + 672
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	l = h + 664
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn2612(m, b+240, b+112, 72416, 1186928)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = w + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = x
	av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = V
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	if w < W {
		B = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	X = 0
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if y <= n {
		z = n
		goto h
	}
	o = n
i:
	if o != 0 {
		goto j
	}
	f = 8
k:
	if f < y {
		o = f
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f
	z = f
h:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = Fn906(m, Z, z*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = A
	if A != 0 {
		goto l
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if at != 2 {
		goto n
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
o:
	m.G0 = b + 304
	return
a:
	an = int32(m.ExcTag)
	aP = int64(m.ExcVals[0])
	m.ExcPending = 0
	if an == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if E != 0 {
		goto r
	}
	L = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	aT = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aT
	if L != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
d:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	C = ab + B*164 + -164
	D = b + 132
	if D == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	c = j
	d = l
	e = k
	E = 0
	goto c
l:
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	B = aa
	goto d
j:
	f = o << 1
	goto k
t:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	aU = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aU
	if P != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ai + -1
	N = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 1
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn1531(m, b+200, b+96, 72416, b+80, 1187000, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	Fn1693(m, b+184, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ag + -1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 2
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	aH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn1531(m, b+136, b+32, 72416, b+16, 1187072, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	al = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if al != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	aN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn2499(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
p:
	F = int32(aP)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 132
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if I == 0 {
		goto f
	}
	if H == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if ao == H {
		goto v
	}
	q = 0
w:
	if q != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+300))
		aq = *(*int32)(unsafe.Add(a, uint32(b)+296))
		ar = *(*int32)(unsafe.Add(a, uint32(b)+292))
		r = q
		s = ar
		t = ap
		u = aq
		v = G
		goto g
	}
	Fn20(m, p, G)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	q = I
	goto w
n:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto o
}
func Fn726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, K, L, k, e, l, n, N, O, P, o, p, Q, R, q, r int64
	var S, T, s, t, U, V, u, v, W, X, w, x, Y, Z, y, aa int64
	var ab, z, ac, ad, A, ae, af int64
	var ag, b, B, g, ah, ai, c, C, i, aj, ak, al, D, E, h, am int32
	var f, an, ao, ap, F, aq, ar, as, at, G, au, av, aw, H, ax, ay int32
	var az int32
	var aA, aB, I, d, J float64
	j = 0
	ag = m.G0
	b = ag - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch B {
	case 0:
		goto h
	case 1:
		d = float64(2784)
		goto b
	case 2:
		goto i
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 33:
		goto m
	case 67:
		goto e
	default:
	}
	if B == 195 {
		goto e
	}
j:
	d = float64(7576)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	J = d
	h = 1
n:
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	f = am + base.I32_trunc_sat_f64_u(J)
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	switch an + -6 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		goto q
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 336
	return
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto f
e:
	d = float64(240)
	goto b
m:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	g = b + 304
	ah = 0
	ai = m.G0
	c = ai - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = *(*float64)(unsafe.Add(a, uint32(b+192)))
	i = C + base.I32_trunc_sat_f64_u(aA)
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == ah {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak != 0 {
		goto s
	}
r:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
d:
	n = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	D = base.I32_wrap_i64(n)
	if D == 33 {
		goto t
	}
	if D != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
g:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	I = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = I
	E = base.I32_wrap_i64(o)
	if E|128 != 195 {
		goto a
	}
	J = I
	h = base.B2i32(E == 195)
	goto n
k:
	d = float64(67976)
	goto b
l:
	d = float64(7560)
	goto b
h:
	d = float64(2584)
	goto b
i:
	d = float64(67960)
	goto b
s:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(C+al)))
	if e == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
u:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto g
t:
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	aB = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aB))
	goto g
v:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	A = 4679424730791411712
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	az = Fn2594(m, b+16, b)
	a = m.M
	if az != 0 {
		goto c
	}
	goto a
w:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	y = 4665051914793123840
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	ay = Fn2594(m, b+112, b+96)
	a = m.M
	if ay == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto f
q:
	if h == 0 {
		goto x
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	H = av
y:
	if H != 117 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	w = 4657900691166068736
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ax = Fn2594(m, b+176, b+160)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto c
p:
	if h == 0 {
		goto z
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	G = as
A:
	if G != 98 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	u = 4679406588849553408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	au = Fn2594(m, b+144, b+128)
	a = m.M
	if au != 0 {
		goto c
	}
	goto a
o:
	if h == 0 {
		goto B
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	F = ao
C:
	switch F&65535 + -98 {
	case 0:
		goto v
	default:
		goto a
	case 12:
		goto D
	case 13:
		goto w
	case 17:
		goto E
	}
B:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	F = ap
	goto C
E:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	s = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	ar = Fn2594(m, b+80, b+64)
	a = m.M
	if ar != 0 {
		goto c
	}
	goto a
D:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	q = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	aq = Fn2594(m, b+48, b+32)
	a = m.M
	if aq != 0 {
		goto c
	}
	goto a
z:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	G = at
	goto A
x:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	H = aw
	goto y
}
func Fn735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, f, F, d, G, H, I, g, J, K, L, N, h, O int32
	var P, Q, R, S, T, i, U, V, W, j, X int32
	var k, l, Y, Z, aa, n, o, ab, ac, p, q, ad, ae, r, s, af int64
	var ag, t, u, ah, ai, v, w, aj, ak, x, y, al, am, z, A, an int64
	var ao, B, C, ap, aq int64
	var e, ar, as, c float64
	D = m.G0
	b = D - 448
	m.G0 = b
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	l = 4681279057151655936
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	Fn1696(m, b+432, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	e = float64(0)
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aa != 1 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(ar, float64(-1)) != 0 {
		c = e
		goto b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f|128 != 195 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = F + base.I32_trunc_sat_f64_u(as)
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	switch G + -9 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	case 5:
		goto g
	case 7:
		goto h
	}
a:
	c = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 448
	return
c:
	return
h:
	if f != 195 {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = V
j:
	if j != 102 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	C = 4681288952756305920
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	X = Fn2594(m, b+240, b+224)
	a = m.M
	if X != 0 {
		c = e
		goto b
	}
	goto a
e:
	if f != 195 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	i = S
l:
	if i != 102 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = 4681287853244678144
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	U = Fn2594(m, b+208, b+192)
	a = m.M
	if U == 0 {
		goto a
	}
	c = e
	goto b
f:
	if f != 195 {
		goto m
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = L
n:
	switch h&65535 + -99 {
	case 0:
		goto o
	default:
		goto a
	case 3:
		goto p
	case 10:
		goto q
	}
g:
	if f != 195 {
		goto r
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	g = H
s:
	switch g&65535 + -97 {
	case 0:
		goto t
	default:
		goto a
	case 5:
		goto u
	}
r:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = I
	goto s
u:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	q = 4681281256174911488
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	K = Fn2594(m, b+48, b+32)
	a = m.M
	if K == 0 {
		goto a
	}
	c = e
	goto b
t:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	o = 4681279606907469824
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	J = Fn2594(m, b+16, b)
	a = m.M
	if J == 0 {
		goto a
	}
	c = e
	goto b
m:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = N
	goto n
q:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	y = 4681286203977236480
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	R = Fn2594(m, b+176, b+160)
	a = m.M
	if R == 0 {
		goto a
	}
	c = e
	goto b
p:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	u = 4681282905442353152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	P = Fn2594(m, b+144, b+128)
	a = m.M
	if P != 0 {
		c = e
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = 4681284554709794816
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Q = Fn2594(m, b+112, b+96)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = e
	goto b
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 4679965140756463616
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	O = Fn2594(m, b+80, b+64)
	a = m.M
	if O == 0 {
		goto a
	}
	c = e
	goto b
k:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = T
	goto l
i:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = W
	goto j
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, A, f, g, h, B, C, D, E, F, G, H, I, J int32
	var K, L, N, i, j, k, O, l, n, o int32
	var P, Q, R, q, S, T, U, V, W, X, Y, Z, aa, ab, p, r int64
	var c, ac, ad, ae, af, ag, ah, s, t, d, ai, aj, ak, al, am, an int64
	var u, v, w, x, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var e, aA, aB, aC, aD, aE, aF, aG float64
	_ = D
	y = m.G0
	b = y - 400
	m.G0 = b
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	Fn2612(m, b+368, b+272, 87784, 1308968)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	if q != 1 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(e, float64(5))&base.F64_ne(e, float64(26))&base.F64_ne(e, float64(27))&base.F64_ne(e, float64(6)) != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	f = b + 256
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	aA = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0) != 0 {
		h = f
		goto j
	}
e:
	h = b + 240
j:
	W = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 400
	return
a:
	return
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	Fn2612(m, b+352, b+224, 87840, 1309040)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l5))) = r
	if base.I32_wrap_i64(p) != 7 {
		goto k
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto f
	}
k:
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	D = Fn2579(m, C+135, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn777(m, b+384, b+208, l2, b+192, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if G != 7 {
		goto c
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aC) != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn2612(m, b+304, b+144, 87808, 1309112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l5))) = t
l:
	I = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if I != 7 {
		goto m
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		goto f
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	Fn777(m, b+384, b+128, l2, b+112, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if K != 7 {
		goto c
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aE) != 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn2612(m, b+304, b+32, 87808, 1309112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l5))) = v
	goto l
i:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
c:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O == 0 {
		goto n
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	l = b + 64
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto g
	}
	if n&2147483519 == 67 {
		goto g
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0) != 0 {
		o = l
		goto o
	}
g:
	o = b + 48
o:
	aw = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto b
f:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == 0 {
		goto p
	}
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto h
	}
	if j&2147483519 == 67 {
		goto h
	}
	aF = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0) != 0 {
		k = i
		goto q
	}
h:
	k = b
q:
	aq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
n:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto b
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, H, I, o, f, p, q, J, K, L, N, O, r, s, P, Q int64
	var e, t, u, v, R, d, S, T, U, V, W, X, w, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, x int64
	var au, b, y, h, av, aw, c, z, l, ax, ay, az, A, aA, aB, B int32
	var C, D, n, j, aC, aD, aE, i, k, E, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP int32
	var aQ, aR, F, G float64
	g = 0
	au = m.G0
	b = au - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 6 {
		goto g
	}
	if y != 33 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	h = b + 576
	av = 0
	aw = m.G0
	c = aw - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b+256)))
	l = z + base.I32_trunc_sat_f64_u(aQ)
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if ax == av {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ay != 0 {
		goto j
	}
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
b:
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	J = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	A = base.I32_wrap_i64(q)
	if A == 33 {
		goto k
	}
	if A != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
f:
	m.G0 = c + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	aA = Fn2593(m, b+240, 7560, 8)
	a = m.M
	if aA != 0 {
		goto m
	}
h:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	B = 72
	C = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[1]))))
	n = C * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(aC) <= uint32(j) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = j + D
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(j)>>4)))) = uint8(B)
	i = j
o:
	k = aB + i
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	r = 4640924231633207296
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	Fn2574(m, i, E, b+160)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn2575(m, i, 1, b+144)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	t = 4640924231633207296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(i)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn776(m, b+624, b+128, b+112, b+96, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn984(m, b+480, b+64, b+48, b+32, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	Fn2499(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 640
	return
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn1693(m, b+624, b+288, b+272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
m:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn2612(m, b+592, b+224, 67040, 1474496)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn1682(m, b+400, b+208, b+192, b+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
g:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Fn1507(m, b+416, b+384)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(w+-1) {
		goto p
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+416))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
	goto d
j:
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(z+az)))
	if f == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto f
k:
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	aR = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aR))
	goto f
n:
	aE = Fn2503(m, D, B)
	a = m.M
	i = aE
	goto o
a:
	return
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	Fn2612(m, b+608, b+352, 67040, 1233368)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	Fn1682(m, b+624, b+336, b+320, b+304)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
p:
	if w == 0 {
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aK = Fn2487(m, b+368)
	a = m.M
	if aK == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, A, B, C, p, q, r, s, D, E, t, F, G, H, I, h int64
	var J, K, L, N, d, O, i, u, P, Q, j, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, v int64
	var an, b, ao, k, ap, aq, w, f, g, ar, as, at, au, av, x, e int32
	var aw, ax, ay, y, az, aA, aB, aC, aD, aE int32
	var aF, c, aG, l, aH, z, aI, n, aJ float64
	_ = ar
	o = 0
	an = m.G0
	b = an - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Fn2612(m, b+288, b+224, 97344, 1233224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	aF = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = base.I32_trunc_sat_f64_u(aF)
	q = p & 4294967295
	if q != 7 {
		goto i
	}
	if k == 0 {
		goto d
	}
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto j
	}
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	Fn1531(m, b+320, b+208, 97344, b+192, 1233296, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	f = w + k
	g = base.I32_wrap_i64(q)
	ar = base.B2i32(g != 72)
	c = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	t = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	if g != 72 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	h = 1
	l = base.F64_convert_i32_u(as)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	if h != 1 {
		goto n
	}
	if base.F64_lt(c, l) != 0 {
		goto e
	}
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 336
	return
a:
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn1690(m, b+320, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+320))
	h = I
	l = aG
	goto m
e:
	if g != 72 {
		goto o
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	e = base.I32_trunc_sat_f64_u(c)
p:
	if 2147483646 < uint32(e) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aw) <= uint32(e) {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ax) <= uint32(e) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(w+ay+e<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto q
	}
	j = 1
	n = base.F64_reinterpret_i64(d)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = n
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn826(m, b+320, b, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = base.F64_add(aJ, float64(1))
	goto k
n:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	au = Fn2606(m, b+160, b+144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != -1 {
		goto d
	}
	goto e
o:
	if g&-129 != 67 {
		goto r
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn1086(m, b+320, b+96, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	goto c
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto s
	}
	x = 0
t:
	e = x
	goto p
s:
	x = -1
	goto t
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn1683(m, b+272, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn1583(m, b+320, b+32, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = Q
	n = aI
	goto h
q:
	if d&4398046511104 == 0 {
		goto u
	}
	y = b + 320
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+320))
	i = O
	z = aH
v:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		n = z
		goto h
	}
	goto b
u:
	i = int64(uint64(d)>>43) & 255
	z = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto v
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn1683(m, b+320, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	goto c
}
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, O, b, P, l, n, i, f, Q, R, S, T, c, U, g, o int32
	var p, V, q, W, r, j, X, Y, s, Z, e, aa, t, ab, u, v int32
	var ac, ad, ae, af, w, ag, x, y, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, z, ax, A, B, ay, az, aA, aB int32
	var aC, aD, aE, aF int32
	var d, C, D, aG, aH, aI, aJ, aK, k, aL, aM, aN, aO, E, F, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, h, a1, a2, a3, a4 int64
	var G, H, I, J, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, K int64
	var bf, bg, L float64
	N = 0
	d = 0
	O = m.G0
	b = O - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[1]))))
	i = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if uint32(Q) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))) = f + n
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = 37
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(f)>>4)))) = uint8(S)
	c = f
g:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(U+c))) = N
	g = c + 32
	o = 0
h:
	p = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	q = V + g
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = C
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	r = W + g
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = C
	j = o + 2
	if 2 != j {
		g = g + 32
		o = j
		goto h
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Y + c + j<<4
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(X)
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Z+c)+4)) = 3
	e = P + c
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bf
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto b
	}
	aa = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	if t == aa {
		goto b
	}
	if uint32(c) < uint32(t) {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	u = int32(uint32(c) >> 5)
	v = ab + u&134217472 + u&224
	aG = *(*int64)(unsafe.Add(a, uint32(v)))
	aH = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aH^-1) == 0 {
		goto b
	}
i:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(c)>>9)))) = uint8(ad)
b:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	Fn2612(m, b+400, b+272, 94816, 1240136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	k = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	bg = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	af = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	if w == af {
		goto c
	}
	if uint32(c) < uint32(w) {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	x = int32(uint32(c) >> 5)
	y = ag + x&134217472 + x&224
	aL = *(*int64)(unsafe.Add(a, uint32(y)))
	aM = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aM^-1) == 0 {
		goto c
	}
j:
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(c)>>9)))) = uint8(ai)
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	Fn2612(m, b+320, b+256, 73896, 1240208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	ak = Fn2593(m, b+240, 94024, 2)
	a = m.M
	if ak == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al == 0 {
		goto l
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	Fn1531(m, b+384, b+224, 99336, b+208, 1240280, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 432
	return
f:
	T = Fn2503(m, n, 37)
	a = m.M
	c = T
	goto g
a:
	return
m:
	Fn2501(m, 42, 67560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	Fn2612(m, b+384, b+192, 73896, 1240352)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	ao = Fn2593(m, b+176, 94016, 2)
	a = m.M
	if ao == 0 {
		goto n
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn2612(m, b+368, b+160, 99352, 1240424)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	aq = Fn2593(m, b+144, 98264, 7)
	a = m.M
	if aq != 0 {
		goto o
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn1693(m, b+320, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
o:
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	at = Fn2579(m, as+779, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(av)
	L = base.F64_convert_i32_u(at)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = L
	aw = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if z == aw {
		goto e
	}
	if uint32(c) < uint32(z) {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	A = int32(uint32(c) >> 5)
	B = ax + A&134217472 + A&224
	a3 = *(*int64)(unsafe.Add(a, uint32(B)))
	a4 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if a3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a4^-1) == 0 {
		goto e
	}
p:
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(c)>>9)))) = uint8(az)
e:
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn2612(m, b+336, b+128, 82112, 1240568)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = 4681564930174877696
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	Fn1689(m, b+320, b+112, b+96, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC == 0 {
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	Fn1531(m, b+320, b+48, 99336, b+32, 1240640, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, c, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, g, J, K, h, L, N, O, P, d, Q int64
	var R, S, T, U, V, e, W, X, i, Y, Z, j int64
	var aa, b, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, k, al, am, an int32
	var ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, l, n, o float64
	_ = an
	f = 0
	aa = m.G0
	b = aa - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	ab = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ab != 7 {
		goto g
	}
	as = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto h
	}
g:
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	c = 0
c:
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	Fn2612(m, b+288, b+240, 87784, 1250936)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if r != 1 {
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_ne(at, float64(5)) != 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	Fn2612(m, b+288, b+224, 87856, 1252520)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	au = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = au
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	Fn2612(m, b+336, b+208, 87976, 1252592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn333(m, b+288, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = c
b:
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn2612(m, b+288, b, 87808, 1252952)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l5))) = o
	if base.I32_wrap_i64(i) != 7 {
		c = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		c = e
		goto c
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar == 0 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
j:
	m.G0 = b + 368
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn2612(m, b+288, b+160, 87784, 1252664)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if D != 1 {
		goto e
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_ne(av, float64(22)) != 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn2612(m, b+352, b+144, 87936, 1252736)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aj != 7 {
		e = c
		goto b
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		e = c
		goto b
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn2612(m, b+288, b+128, 87784, 1252808)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	g = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	ax = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = base.B2i32(g == 1) & base.F64_eq(ax, float64(30))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(k)
	if k != 1 {
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
k:
	h = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(h+-1) {
		goto l
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+336))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		e = c
		goto b
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Fn2612(m, b+320, b+96, 87840, 1252880)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 6 {
		goto m
	}
	an = Fn2579(m, ac+580, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	U = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	Fn851(m, b+288, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = 6
	goto b
l:
	if h == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	al = Fn2487(m, b+112)
	a = m.M
	if al != 0 {
		e = c
		goto b
	}
	goto f
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto j
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, v, w, x, y, z, A, B, C, D, E, F, G, g, h, f int64
	var i, H, I, J, K, L, N, j, O, P, Q, R, S, k, T, U int64
	var V, W, X, Y, l, Z, aa, n int64
	var ab, b, ac, ad, ae, af, ag, ah, ai, o, p, q, aj, r, ak, al int32
	var am, s, an, ao int32
	var ap, d, e, t, u, aq, ar, as float64
	_ = aj
	c = 0
	ab = m.G0
	b = ab - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Fn2612(m, b+272, b+192, 87824, 1258784)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ad != 7 {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto f
	}
e:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	Fn2612(m, b+256, b+176, 87824, 1258856)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	Fn2612(m, b+240, b+160, 87936, 1258928)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn2612(m, b+224, b+144, 69344, 1259000)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
f:
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn2612(m, b+288, b+128, 87936, 1259072)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn2612(m, b+288, b+112, 69344, 1259144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l3))) = d
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if f != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	o = base.B2i32(i != 1) | base.F64_ne(d, e)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(o)
	if o != 0 {
		goto c
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 304
	return
a:
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn2612(m, b+288, b+64, 99432, 1259216)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+288))
	j = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	if base.I32_wrap_i64(j) != 1 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
d:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	ar = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_add(ar, float64(1))
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	if base.I32_wrap_i64(k) == 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn1531(m, b+288, b+32, 99432, b+16, 1259288, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = base.B2i32(l != 7) | base.B2i32(base.I32_trunc_sat_f64_u(as) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(s)
	if s != 1 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn850(m, b+256, l1, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
g:
	p = base.I32_wrap_i64(i)
	q = base.I32_wrap_i64(f)
	if q&-129 != 67 {
		goto j
	}
	if p&-129 == 67 {
		goto k
	}
j:
	if q == p {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4607182418800017408
	goto c
k:
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	r = Fn2594(m, b+96, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	if r != 0 {
		goto m
	}
	u = float64(1)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = u
	if r != 0 {
		goto b
	}
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	aj = base.B2i32(base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e))
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e) {
		goto o
	}
	t = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e) {
		goto c
	}
	goto b
o:
	t = float64(1)
	goto p
m:
	u = float64(0)
	goto n
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn989(m, b+208, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, b, q, r, s, n, h, H, I, J, K, g, L, t, i int32
	var u, N, O, P, v, f, Q, R, c, w, o, S, T, U, x, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var d, aj, ak, al, am, an, ao, ap, aq, ar, as, y, e, z, A, at int64
	var au, av, aw, ax, B, j, ay, az, aA, aB, aC, k, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, l, aV int64
	var aW, aX, aY, C, aZ, a0, a1 int64
	var a2, a3, D, E, p, a4 float64
	_ = O
	F = 0
	d = 0
	G = m.G0
	b = G - 640
	m.G0 = b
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
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[1]))))
	n = r * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(H) <= uint32(h) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = h + s
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = 72
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(h)>>4)))) = uint8(J)
	g = h
f:
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	i = t + g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	u = g + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	base.MemoryFill(m, t+u, int32(0), int32(32))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(q+g))) = N
	aj = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	O = 8
	ak = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	am = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	Fn1121(m, b+592, b+352, b+336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 33 {
		goto g
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	f = b + 480
	Q = 0
	R = m.G0
	c = R - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = *(*float64)(unsafe.Add(a, uint32(b+320)))
	o = w + base.I32_trunc_sat_f64_u(a2)
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if S == Q {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if T != 0 {
		goto i
	}
h:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
b:
	A = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	x = base.I32_wrap_i64(A)
	if x == 33 {
		goto j
	}
	if x != 6 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
c:
	m.G0 = c + 48
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	V = Fn2593(m, b+304, 64280, 8)
	a = m.M
	E = base.F64_convert_i32_s(V)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = E
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	Fn1689(m, b+560, b+288, b+272, b+256, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	p = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = p
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	Fn1682(m, b+432, b+224, b+208, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn1085(m, b+400, b+176, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	Fn1486(m, b+544, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	ac = Fn2579(m, ab+35, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ac)
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ae = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(a4))+12))
	if ae == 0 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn2612(m, b+496, b+128, 64352, 1050912)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn1682(m, b+512, b+112, b+96, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = p
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	Fn1085(m, b+400, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 640
	return
e:
	K = Fn2503(m, s, 72)
	a = m.M
	g = K
	goto f
a:
	return
g:
	if v == 6 {
		goto n
	}
	D = float64(0)
o:
	E = D
	goto l
i:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(w+U)))
	if e == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto c
j:
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a3))
	goto c
n:
	D = float64(1)
	goto o
m:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	aV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1219(m, b+512, b+64, b+48, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, B, C, D, E, F, h, i, j, k, G, e, l, n, H, I int64
	var J, K, o, p, L, N, q, r, O, P, Q, R, s, S, T, t int64
	var u, U, V, W, X, Y, Z int64
	var aa, b, ab, v, ac, ad, ae, af, ag, f, w, ah, ai, aj, ak, al int32
	var am, g, x, an int32
	var y, ao, c, ap, aq, z, A, ar, as float64
	d = 0
	aa = m.G0
	b = aa - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	v = Fn2481(m, ab, 40)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 40
	y = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto g
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ag+v))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != w) == w {
		goto c
	}
	l = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1090(m, b+352, b+192, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aq, float64(0)) != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1129(m, l0, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	p = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn1139(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1312(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 40
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(s+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
b:
	m.G0 = b + 368
	return
a:
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B&4294967167 != 67 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	i = h + -1
	if 3 < uint64(i) {
		goto f
	}
	switch base.I32_wrap_i64(i) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	j = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(j) {
		goto l
	}
	k = j
m:
	e = k
	goto d
i:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn982(m, b+272, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
f:
	e = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	G = Fn2603(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = G
	goto d
l:
	k = 9221120237041090560
	goto m
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ar) == 57576 {
		goto b
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1139(m, b+352, b+48, b+32, 132808088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != x) == x {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1148(m, b+320, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	if s == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	al = Fn2487(m, b+64)
	a = m.M
	if al == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, B, C, D, E, F, h, i, j, k, G, e, l, n, H, I int64
	var J, K, o, p, L, N, q, r, O, P, Q, R, s, S, T, t int64
	var u, U, V, W, X, Y, Z int64
	var aa, b, ab, v, ac, ad, ae, af, ag, f, w, ah, ai, aj, ak, al int32
	var am, g, x, an int32
	var y, ao, c, ap, aq, z, A, ar, as float64
	d = 0
	aa = m.G0
	b = aa - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	v = Fn2481(m, ab, 45)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 45
	y = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto g
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ag+v))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != w) == w {
		goto c
	}
	l = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1090(m, b+352, b+192, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aq, float64(0)) != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1129(m, l0, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	p = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn1139(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1312(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 45
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(s+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
b:
	m.G0 = b + 368
	return
a:
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B&4294967167 != 67 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	i = h + -1
	if 3 < uint64(i) {
		goto f
	}
	switch base.I32_wrap_i64(i) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	j = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(j) {
		goto l
	}
	k = j
m:
	e = k
	goto d
i:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn982(m, b+272, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
f:
	e = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	G = Fn2603(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = G
	goto d
l:
	k = 9221120237041090560
	goto m
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ar) == 57640 {
		goto b
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1139(m, b+352, b+48, b+32, 132808088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != x) == x {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1148(m, b+320, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	if s == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	al = Fn2487(m, b+64)
	a = m.M
	if al == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, B, C, D, E, F, h, i, j, k, G, e, l, n, H, I int64
	var J, K, o, p, L, N, q, r, O, P, Q, R, s, S, T, t int64
	var u, U, V, W, X, Y, Z int64
	var aa, b, ab, v, ac, ad, ae, af, ag, f, w, ah, ai, aj, ak, al int32
	var am, g, x, an int32
	var y, ao, c, ap, aq, z, A, ar, as float64
	d = 0
	aa = m.G0
	b = aa - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	v = Fn2481(m, ab, 43)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 43
	y = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto g
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ag+v))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != w) == w {
		goto c
	}
	l = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1090(m, b+352, b+192, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aq, float64(0)) != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1129(m, l0, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	p = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn1139(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1312(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 43
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(s+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
b:
	m.G0 = b + 368
	return
a:
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B&4294967167 != 67 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	i = h + -1
	if 3 < uint64(i) {
		goto f
	}
	switch base.I32_wrap_i64(i) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	j = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(j) {
		goto l
	}
	k = j
m:
	e = k
	goto d
i:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn982(m, b+272, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
f:
	e = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	G = Fn2603(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = G
	goto d
l:
	k = 9221120237041090560
	goto m
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ar) == 57648 {
		goto b
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1139(m, b+352, b+48, b+32, 132808088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != x) == x {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1148(m, b+320, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	if s == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	al = Fn2487(m, b+64)
	a = m.M
	if al == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, B, C, D, E, F, h, i, j, k, G, e, l, n, H, I int64
	var J, K, o, p, L, N, q, r, O, P, Q, R, s, S, T, t int64
	var u, U, V, W, X, Y, Z int64
	var aa, b, ab, v, ac, ad, ae, af, ag, f, w, ah, ai, aj, ak, al int32
	var am, g, x, an int32
	var y, ao, c, ap, aq, z, A, ar, as float64
	d = 0
	aa = m.G0
	b = aa - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	v = Fn2481(m, ab, 44)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 44
	y = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto g
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ag+v))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != w) == w {
		goto c
	}
	l = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1090(m, b+352, b+192, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aq, float64(0)) != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1129(m, l0, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	p = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn1139(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1312(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 44
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(s+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
b:
	m.G0 = b + 368
	return
a:
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B&4294967167 != 67 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	i = h + -1
	if 3 < uint64(i) {
		goto f
	}
	switch base.I32_wrap_i64(i) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	j = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(j) {
		goto l
	}
	k = j
m:
	e = k
	goto d
i:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn982(m, b+272, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
f:
	e = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	G = Fn2603(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = G
	goto d
l:
	k = 9221120237041090560
	goto m
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ar) == 57688 {
		goto b
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1139(m, b+352, b+48, b+32, 132808088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != x) == x {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1148(m, b+320, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	if s == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	al = Fn2487(m, b+64)
	a = m.M
	if al == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, af, b, G, h, ag, H, I, w, x, l, J, n, o, K, ah int32
	var L, N, y, p, ai, aj, ak, al, d, O, P, q, Q, am, k, R int32
	var i, an, ao, ap, S, aq, z, ar, as, at, T, A, au, U, V, B int32
	var r, av, aw, ax, ay, c, az, W, s, X, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI int32
	var Y, C, e, Z, aJ, aK, aL, aM, f, aN, aO, aP, aQ, D, aR, aS int64
	var aT, E, aa, ab, aU, aV, aW, aX, aY, aZ, a0, a1, t, u int64
	var a2, ac, j, v, F, a3, g, a4, ad float64
	ae = 0
	Y = 0
	af = m.G0
	b = af - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = G + base.I32_trunc_sat_f64_u(a2)
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = base.F64_convert_i32_u(ag)
	j = base.F64_add(ac, ac)
	if base.F64_gt(j, float64(-2.147483649e+09)) == ae {
		goto d
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto d
	}
	w = base.I32_trunc_sat_f64_s(j)
h:
	x = 0
	if x < w {
		goto i
	}
	l = x
j:
	J = 4
	if J < l {
		goto k
	}
	n = J
l:
	if 16777217 <= l {
		goto m
	}
	o = n << 3
	K = o + 16
	if uint32(K) < 8193 {
		goto n
	}
	ah = Fn2503(m, K, 72)
	a = m.M
	d = ah
e:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	q = P + d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	Q = d + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	if o == O {
		goto o
	}
	base.MemoryFill(m, P+Q, int32(0), o)
o:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am == 0 {
		goto p
	}
	v = float64(0)
	k = 0
q:
	if -1 < k {
		i = k
		goto r
	}
	if base.F64_gt(v, float64(0)) != 0 {
		goto s
	}
	R = 0
t:
	i = R
r:
	if 2147483646 < uint32(i) {
		goto f
	}
	if base.F64_ne(v, base.F64_convert_i32_u(i)) != 0 {
		goto f
	}
	F = float64(0)
	C = 0
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(an) <= uint32(i) {
		g = F
		f = C
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(ao) <= uint32(i) {
		g = F
		f = C
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(G+ap+i<<3)))
	if e == 0 {
		g = F
		f = C
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	g = base.F64_reinterpret_i64(e)
	f = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	z = base.I32_wrap_i64(f)
	if z&-129 == 67 {
		goto c
	}
	if z < 6 {
		goto c
	}
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g) == 0) != 0 {
		goto c
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	Fn1121(m, b+336, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if base.I32_wrap_i64(D) != 6 {
		goto v
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn2586(m, b+336, d, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	Fn2586(m, b+336, d, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	T = k + 1
	if T < k {
		goto w
	}
	A = T
x:
	ad = base.F64_convert_i32_s(A)
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(ad, base.F64_convert_i32_u(au)) != 0 {
		v = ad
		k = A
		goto q
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4678327418186891264
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	U = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[1]))))
	B = U * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	av = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if uint32(av) <= uint32(r) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))) = r + V
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = 72
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(r)>>4)))) = uint8(ax)
	c = r
z:
	az = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	s = W + c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 7
	X = c + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	base.MemoryFill(m, W+X, int32(0), int32(56))
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn2578(m, c, 0, b+96)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn2578(m, c, 1, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	Fn2578(m, c, 2, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	Fn2578(m, c, 3, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn2578(m, c, 4, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	Fn2578(m, c, 5, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn2578(m, c, 6, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 352
	return
d:
	if base.F64_lt(j, float64(0)) != 0 {
		goto A
	}
	H = 2147483647
B:
	if base.F64_ne(j, j) != 0 {
		goto C
	}
	I = H
D:
	w = I
	goto h
A:
	H = -2147483648
	goto B
C:
	I = 0
	goto D
i:
	l = w
	goto j
k:
	n = l
	goto l
m:
	Fn2571(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[70]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[1]))))
	y = L * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if !(uint32(ai) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))) = p + N
		aj = *(*int32)(unsafe.Add(a, _consts[4]))
		ak = 72
		*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(p)>>4)))) = uint8(ak)
		d = p
		goto e
	}
	al = Fn2503(m, N, 72)
	a = m.M
	d = al
	goto e
v:
	Fn2501(m, 42, 45336)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 45288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	R = -1
	goto t
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = a3
	f = aM
	goto b
f:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = v
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	Fn1121(m, b+336, b+192, b+176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
u:
	if e&4398046511104 != 0 {
		S = b + 336
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto g
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	f = int64(uint64(e)>>43) & 255
	goto b
a:
	return
w:
	A = 2147483647
	goto x
y:
	ay = Fn2503(m, V, 72)
	a = m.M
	c = ay
	goto z
}
func Fn1077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, D, E, ae, af, F, ag, ah, ai, aj, ak, al, am, an, G, H int64
	var ao, ap, v, I, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, J, aE, aF, aG, aH, aI, aJ, K, L, aK, aL, aM, aN int64
	var aO, b, w, aP, aQ, aR, aS, N, O, P, aT, Q, j, aU, k, l int32
	var R, e, S, T, f, x, aV, y, z, aW, U, V, W, X, aX, Y int32
	var n, aY, o, p, Z, g, aa, ab, h, A, aZ, B, C, a0, ac, ad int32
	var a1, a2, q, a3 int32
	var a4, a5, a6, a7, r, a8, s, c, a9, t, ba, u, d float64
	i = 0
	aO = m.G0
	b = aO - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&-129 == 67 {
		goto d
	}
	if w < 6 {
		goto d
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a4) == 0) != 0 {
		goto d
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn1139(m, b+288, b+192, b+176, -2059810993)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	if base.I32_wrap_i64(F) != 0 {
		goto g
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4674584680605941760
p:
	G = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn1139(m, b+336, b+144, b+128, 1841185875)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	if base.I32_wrap_i64(v) != 0 {
		goto h
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
q:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(a7))))
	if O != -1 {
		V = O
		goto r
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	P = b + 96
	r = float64(0)
	aT = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	a8 = *(*float64)(unsafe.Add(a, uint32(P)))
	j = Q + base.I32_trunc_sat_f64_u(a8)
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(Q+(aU-k)+-4)))
	if l < aT {
		c = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if -1 < R {
		z = R
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(P)+8))
	e = base.I32_wrap_i64(az)
	if 83 <= e {
		goto s
	}
	f = 1
e:
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < x {
		goto t
	}
	if l < k {
		c = r
		goto b
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(l-k), base.F64_convert_i32_u(f)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto j
	}
	y = base.I32_trunc_sat_f64_s(s)
u:
	if y < 0 {
		c = r
		goto b
	}
	z = y
i:
	c = base.F64_convert_i32_u(z)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	U = base.I32_trunc_sat_f64_s(c)
v:
	V = U
r:
	if V != 0 {
		goto w
	}
	q = b + 272
l:
	aM = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 352
	return
d:
	Fn2501(m, 42, 33008)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if ah&4294967167 != 67 {
		goto x
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
y:
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	goto p
x:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	Fn982(m, b+336, b+160)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto y
h:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if aq&4294967167 != 67 {
		goto z
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
A:
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	goto q
z:
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn982(m, b+336, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto A
s:
	if !(85 <= uint32(e)) {
		f = 2
		goto e
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto e
	}
	if e == 90 {
		goto B
	}
	S = 8
C:
	if e == 89 {
		goto D
	}
	T = S
E:
	f = T
	goto e
B:
	S = 4
	goto C
D:
	T = 2
	goto E
j:
	aV = Fn2490(m, s)
	a = m.M
	y = aV
	goto u
t:
	if x*f+k <= l {
		z = x
		goto i
	}
	c = r
	goto b
k:
	aW = Fn2490(m, c)
	a = m.M
	U = aW
	goto v
w:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	W = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(a9))))
	if W != -1 {
		ad = W
		goto F
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	X = b + 80
	t = float64(0)
	aX = 0
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = *(*float64)(unsafe.Add(a, uint32(X)))
	n = Y + base.I32_trunc_sat_f64_u(ba)
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(Y+(aY-o)+-4)))
	if p < aX {
		d = t
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < Z {
		C = Z
		goto m
	}
	aC = *(*int64)(unsafe.Add(a, uint32(X)+8))
	g = base.I32_wrap_i64(aC)
	if 83 <= g {
		goto G
	}
	h = 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < A {
		goto H
	}
	if p < o {
		d = t
		goto c
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(h)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto n
	}
	B = base.I32_trunc_sat_f64_s(u)
I:
	if B < 0 {
		d = t
		goto c
	}
	C = B
m:
	d = base.F64_convert_i32_u(C)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	ac = base.I32_trunc_sat_f64_s(d)
J:
	ad = ac
F:
	if ad != 0 {
		goto K
	}
	q = b + 304
	goto l
G:
	if !(85 <= uint32(g)) {
		h = 2
		goto f
	}
	if !(87 <= uint32(g)) {
		h = 4
		goto f
	}
	if g == 90 {
		goto L
	}
	aa = 8
M:
	if g == 89 {
		goto N
	}
	ab = aa
O:
	h = ab
	goto f
L:
	aa = 4
	goto M
N:
	ab = 2
	goto O
n:
	aZ = Fn2490(m, u)
	a = m.M
	B = aZ
	goto I
H:
	if A*h+o <= p {
		C = A
		goto m
	}
	d = t
	goto c
o:
	a0 = Fn2490(m, d)
	a = m.M
	ac = a0
	goto J
K:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4674777095140802560
	if J&4294967167 == 67 {
		goto P
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn982(m, b+320, b+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
P:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn1167(m, b+208, b+48, b+32)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn2604(m, b+256, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	q = b + 256
	goto l
}
func Fn1101(m *base.Module, l0 int32, l1 int32) {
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
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a1 != 0 {
		goto w
	}
	Fn2505(m)
	a = m.M
	goto g
f:
	Fn2501(m, 45, 28800)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 45, 28800)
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
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag+13)>>3))+uint32(_consts[70]))))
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
	Fn989(m, b+32, b+16)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	bJ = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bJ) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[73]))
	ba = Fn2475(m, a9, 16784746, g)
	a = m.M
	Fn1303(m)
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
	bF = *(*int64)(unsafe.Add(a, _consts[74]))
	bG = *(*int64)(unsafe.Add(a, _consts[75]))
	aC = bF + bG
	O = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	bH = *(*int64)(unsafe.Add(a, _consts[77]))
	if bH < 51 {
		Q = O
		goto Q
	}
	bI = *(*int64)(unsafe.Add(a, _consts[78]))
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
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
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
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn2524(m, aC)
	a = m.M
ab:
	if uint32(l) < 8193 {
		goto ac
	}
	a3 = Fn2525(m, l, ad)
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[70]))))
	a4 = Fn2523(m, C)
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
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	if bf != 0 {
		goto ad
	}
	Fn2505(m)
	a = m.M
	goto j
ae:
	w = E
	x = al
	goto c
af:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bO = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bO) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[73]))
	bo = Fn2475(m, bn, 16784746, h)
	a = m.M
	Fn1303(m)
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
	bK = *(*int64)(unsafe.Add(a, _consts[74]))
	bL = *(*int64)(unsafe.Add(a, _consts[75]))
	aL = bK + bL
	R = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	bM = *(*int64)(unsafe.Add(a, _consts[77]))
	if bM < 51 {
		T = R
		goto ah
	}
	bN = *(*int64)(unsafe.Add(a, _consts[78]))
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
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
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
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn2524(m, aL)
	a = m.M
as:
	if uint32(n) < 8193 {
		goto at
	}
	bh = Fn2525(m, n, aj)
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[70]))))
	bi = Fn2523(m, G)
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
	Fn989(m, b+32, b)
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
func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, e, k, d, q, N, O, P, Q, r, R, S, s, T, U int32
	var V, W, X, Y, Z, aa, ab, l, f, t, n, ac, u, v, w, ad int32
	var ae, x, af, ag, ah, ai, aj, ak int32
	var g, y, z, A, al, am, an, ao, ap, aq, ar, h, as, B, at, C int64
	var au, av, D, aw, ax, ay, az, c, aA, aB, E, aC, F, aD, o, aE int64
	var aF, aG, aH, aI, aJ int64
	var aK, G, aL, aM, p, aN, H, I, J, aO, i, j, aP, aQ, K float64
	L = m.G0
	b = L - 192
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto e
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aK)
	if g != 7 {
		goto k
	}
	if e == 0 {
		goto e
	}
k:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = base.I32_wrap_i64(y)
	if k < 6 {
		goto f
	}
	if k&-129 == 67 {
		goto f
	}
	d = base.I32_wrap_i64(g)
	if d&-129 == 67 {
		goto b
	}
	if d < 6 {
		goto b
	}
	z = g & 4294967295
	if base.B2i32(z == 7)&base.B2i32(e == 0) != 0 {
		goto b
	}
	if d == 33 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	q = base.I32_wrap_i64(A)
	if q == 7 {
		goto g
	}
	if q != 33 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	Fn1131(m, b+160, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = ao
	p = aL
m:
	if base.I32_wrap_i64(h) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = p
	B = h
	H = p
n:
	if k != base.I32_wrap_i64(B) {
		goto o
	}
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto b
	}
o:
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	s = base.I32_wrap_i64(C)
	if s == 7 {
		goto i
	}
	if s != 33 {
		goto p
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1245(m, b+176, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(D+-1) {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+176))
	J = float64(0)
	i = base.F64_convert_i32_u(base.F64_gt(I, J) | base.F64_lt(I, J) ^ 1)
d:
	if base.F64_ne(i, float64(0)) != 0 {
		goto r
	}
s:
	Z = Fn1328(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z != 7 {
		goto t
	}
	if Z == e {
		goto u
	}
t:
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	c = y
	j = G
v:
	l = base.I32_trunc_sat_f64_u(j)
	if c != 7 {
		goto w
	}
	if l == 0 {
		goto c
	}
w:
	if c != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	n = 1
y:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn1129(m, b+176, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	if base.I32_wrap_i64(E) == 7 {
		goto z
	}
	x = n
A:
	Fn1412(m, b+128, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+128))
	o = aD
	K = aQ
B:
	if o != 0 {
		c = o
		j = K
		goto v
	}
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1148(m, b+176, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	m.G0 = b + 192
	return
e:
	Fn2501(m, 42, 3408)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 3448)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 3496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2501(m, 42, 3552)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1412(m, b+144, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+144))
	B = as
	H = aN
	goto n
g:
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = Q + base.I32_trunc_sat_f64_u(aM)
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	h = ar
	p = base.F64_convert_i32_s(R)
	goto m
l:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn1129(m, b+176, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if P != 7 {
		goto h
	}
	goto g
a:
	return
i:
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aO))+4)))
	i = base.F64_convert_i32_u(Y & 1)
	goto d
p:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn1129(m, b+160, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if W != 7 {
		goto s
	}
	goto i
q:
	if base.B2i32(D == 0) != 0 {
		i = base.F64_convert_i32_u(int32(1))
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	U = Fn2487(m, b+64)
	a = m.M
	i = base.F64_convert_i32_u(base.B2i32(U == 0))
	goto d
C:
	Fn2501(m, 42, 3600)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = ab + u
	F = int64(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if F == 0 {
		x = v
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	o = F
	K = base.F64_convert_i32_s(ad)
	goto B
x:
	f = base.I32_wrap_i64(c)
	if f != d {
		goto D
	}
	if l == e {
		goto C
	}
D:
	if f == 33 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	t = 7
	if f == t {
		u = l
		v = t
		goto j
	}
	n = f
	goto y
z:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = base.I32_trunc_sat_f64_u(aP)
	v = n
	goto j
}
func Fn1191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, b, c, z, e, an, r, A, B, o, C, D, E, F, ao int32
	var ap, s, G, p, H, d, t, I, j, J, K, L, N, aq, O, ar int32
	var P, k, Q, R, S, T, as, U, at, u, V, W, X, Y, au, av int32
	var Z, v, aa, w, ab, ac, x, ad, aw, ax, ay int32
	var q, az, f, aA, aB, aC, aD, aE, ae, af, aF, y, aG, aH, aI, l float64
	var ag, aJ, ah, g, h float64
	var ai, aj, ak, n, aK, aL, i int64
	_ = al
	al = 0
	am = m.G0
	b = am - 32
	m.G0 = b
	q = float64(1)
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	z = c + l1*24
	az = *(*float64)(unsafe.Add(a, _consts[79]))
	e = z + base.I32_trunc_sat_f64_u(az)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch an + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		h = q
		i = 2
	case 4:
		goto k
	case 5, 8:
		goto l
	case 7:
		goto m
	case 9:
		goto n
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
d:
	g = float64(0)
	goto a
n:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1191(m, b+16, aw)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+16))
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = l
	if 1 < uint64(n+-1) {
		goto o
	}
	ag = float64(0)
	if base.F64_gt(l, ag)|base.F64_lt(l, ag) != 1 {
		goto c
	}
	h = l
	i = n
	goto b
l:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac == -1 {
		g = q
		goto a
	}
	x = ac
p:
	Fn1191(m, b+16, x)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(aH, float64(0)) != 0 {
		goto d
	}
	aI = *(*float64)(unsafe.Add(a, _consts[79]))
	ad = *(*int32)(unsafe.Add(a, uint32(c+x*24+base.I32_trunc_sat_f64_u(aI))+16))
	if ad != -1 {
		x = ad
		goto p
	}
	g = q
	goto a
m:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa == -1 {
		goto d
	}
	w = aa
	af = float64(0)
q:
	Fn1191(m, b+16, w)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(aF, float64(0)) != 0 {
		goto r
	}
	y = af
s:
	aG = *(*float64)(unsafe.Add(a, _consts[79]))
	ab = *(*int32)(unsafe.Add(a, uint32(c+w*24+base.I32_trunc_sat_f64_u(aG))+16))
	if ab != -1 {
		w = ab
		af = y
		goto q
	}
	g = y
	goto a
k:
	ak = 2
	*(*int64)(unsafe.Add(a, _consts[80])) = ak
	*(*int64)(unsafe.Add(a, _consts[81])) = 4607182418800017408
	h = q
	i = ak
	goto b
j:
	aj = 2
	*(*int64)(unsafe.Add(a, _consts[80])) = aj
	*(*int64)(unsafe.Add(a, _consts[81])) = 4607182418800017408
	h = float64(0)
	i = aj
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s < 1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = G
t:
	aB = *(*float64)(unsafe.Add(a, _consts[82]))
	H = c + base.I32_trunc_sat_f64_u(aB) + p<<3
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	if d < 256 {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 2
	*(*int64)(unsafe.Add(a, _consts[84])) = 4607182418800017408
e:
	if s != 0 {
		goto v
	}
	ae = float64(1)
w:
	g = ae
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r < 65536 {
		goto x
	}
	f = base.F64_convert_i32_u(int32(uint32(r+-65536)>>10) + 55296)
y:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	o = base.I32_trunc_sat_f64_s(f)
z:
	if o < 256 {
		goto A
	}
	ai = 2
	*(*int64)(unsafe.Add(a, _consts[83])) = ai
	*(*int64)(unsafe.Add(a, _consts[84])) = 4607182418800017408
	h = float64(0)
	i = ai
	goto b
x:
	f = base.F64_convert_i32_s(r)
	goto y
f:
	if base.F64_lt(f, float64(0)) != 0 {
		goto B
	}
	A = 2147483647
C:
	if base.F64_ne(f, f) != 0 {
		goto D
	}
	B = A
E:
	o = B
	goto z
B:
	A = -2147483648
	goto C
D:
	B = 0
	goto E
A:
	aA = *(*float64)(unsafe.Add(a, _consts[85]))
	C = o>>3 + base.I32_trunc_sat_f64_u(aA)
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto F
	}
	E = D
G:
	F = c + E
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ap = int32(int64(ao) | int64(int32(1)<<(uint(o&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ap)
	g = float64(0)
	goto a
F:
	E = C
	goto G
u:
	t = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = 255
	if t < I {
		goto H
	}
	j = I
I:
	if t < 256 {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 2
	*(*int64)(unsafe.Add(a, _consts[84])) = 4607182418800017408
J:
	if j < d {
		goto g
	}
	if (j+d)&1 != 0 {
		P = d
		goto K
	}
	aC = *(*float64)(unsafe.Add(a, _consts[85]))
	J = d>>3 + base.I32_trunc_sat_f64_u(aC)
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto L
	}
	L = K
M:
	N = c + L
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = 1
	ar = int32(int64(aq) | int64(O<<(uint(d&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ar)
	P = d + O
K:
	if j == d {
		goto g
	}
	k = P
N:
	aD = *(*float64)(unsafe.Add(a, _consts[85]))
	Q = k>>3 + base.I32_trunc_sat_f64_u(aD)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto O
	}
	S = R
P:
	T = c + S
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = 1
	at = int32(int64(as) | int64(U<<(uint(k&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	u = k + U
	aE = *(*float64)(unsafe.Add(a, _consts[85]))
	V = u>>3 + base.I32_trunc_sat_f64_u(aE)
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto Q
	}
	X = W
R:
	Y = c + X
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	av = int32(int64(au) | int64(int32(1)<<(uint(u&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(av)
	if u < j {
		k = k + 2
		goto N
	}
g:
	Z = p + 1
	if Z < p {
		goto S
	}
	v = Z
T:
	if v < s+G {
		p = v
		goto t
	}
	goto e
H:
	j = t
	goto I
L:
	L = J
	goto M
O:
	S = Q
	goto P
Q:
	X = V
	goto R
S:
	v = 2147483647
	goto T
v:
	ae = float64(0)
	goto w
r:
	y = float64(1)
	goto s
c:
	aJ = *(*float64)(unsafe.Add(a, _consts[79]))
	ay = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(aJ))+4))
	if ay != 0 {
		goto U
	}
	ah = float64(1)
V:
	g = ah
	goto a
o:
	if n == 0 {
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	ax = Fn2487(m, b)
	a = m.M
	if ax != 0 {
		h = l
		i = n
		goto b
	}
	goto c
U:
	ah = float64(0)
	goto V
}
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, p, aj, ak, al, am, an, q, ao, ap, aq, ar, e, t, u int32
	var r, g, as, at, au, av, c, aw, h, v, w, ax, x, ay, y, z int32
	var az, i, f, aA, aB, A, aC, B, C, aD, aE, aF, aG, D, aH, E int32
	var F, aI, aJ, G, aK, aL, H, I, s, j, aM, aN, aO, aP, d, aQ int32
	var k, J, K, aR, L, aS, N, O, aT, l, aU, P, aV, Q, R, aW int32
	var aX, aY, aZ, S, a0, T, U, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc int32
	var bd, V, W float64
	var be, bf, X, Y, bg, bh, bi, bj, bk, bl, n, Z, aa, bm, bn, bo int64
	var bp, bq, ab, br, bs, bt, bu, ac, bv, bw, bx, by, ad, ae, af, bz int64
	var bA, bB, bC, bD, bE, o, ag, ah, bF, bG, bH, bI int64
	_ = aA
	ai = m.G0
	b = ai - 368
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&-129 == 67 {
		goto b
	}
	if p < 6 {
		goto b
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bd) == 0) != 0 {
		goto b
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	Fn1278(m, b+352, b+256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 6 {
		goto g
	}
	X = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn1121(m, b+352, b+240, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if am != 6 {
		goto h
	}
	an = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86]))) = 2
	*(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[87]))) = 4506417125916672
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	Fn2575(m, 1049216, an, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	Fn2575(m, 1049216, 1, b+192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87]))) = 2
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	Z = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	Fn2446(m, l0, b+176, b+160, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
i:
	m.G0 = b + 368
	return
j:
	Fn2501(m, 42, 38128)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 38128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 38544)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	V = *(*float64)(unsafe.Add(a, uint32(b)+352))
	W = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = 0
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[1]))))
	r = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	if uint32(as) <= uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2]))) = g + u
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = 37
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(g)>>4)))) = uint8(au)
	c = g
l:
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aw+c))) = ar
	h = c + 32
	v = 0
m:
	w = 0
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	x = ax + h
	*(*uint8)(unsafe.Add(a, uint32(x+-16))) = uint8(w)
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(x+-24))) = ab
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	y = ay + h
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(y+-8))) = ab
	z = v + 2
	if 2 != z {
		h = h + 32
		v = z
		goto m
	}
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(az+c)+4)) = 2
	i = e + c
	f = base.I32_wrap_i64(bq)
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = V
	aA = base.B2i32(uint32(f) < 3)
	if uint32(f) < 3 {
		goto c
	}
	aB = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if A == aB {
		goto c
	}
	if uint32(c) < uint32(A) {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	B = int32(uint32(c) >> 5)
	C = aC + B&134217472 + B&224
	br = *(*int64)(unsafe.Add(a, uint32(C)))
	bs = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if br&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bs^-1) == 0 {
		goto c
	}
n:
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(c)>>9)))) = uint8(aE)
c:
	aF = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = W
	aG = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if D == aG {
		goto e
	}
	if uint32(c) < uint32(D) {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	E = int32(uint32(c) >> 5)
	F = aH + E&134217472 + E&224
	bt = *(*int64)(unsafe.Add(a, uint32(F)))
	bu = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if bt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bu^-1) == 0 {
		goto e
	}
o:
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>9)))) = uint8(aJ)
e:
	G = *(*int32)(unsafe.Add(a, _consts[88]))
	aK = Fn2579(m, G+5, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[1]))))
	s = H * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	if uint32(aM) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2]))) = j + I
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = 37
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(j)>>4)))) = uint8(aO)
	d = j
q:
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aQ+d))) = 0
	k = d + 32
	J = 0
r:
	K = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	L = aR + k
	*(*uint8)(unsafe.Add(a, uint32(L+-16))) = uint8(K)
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(L+-24))) = ac
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	N = aS + k
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(N+-8))) = ac
	O = J + 2
	if 2 != O {
		k = k + 32
		J = O
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aT+d)+4)) = 2
	l = e + d
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = V
	if uint32(f) < 3 {
		goto d
	}
	aU = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if P == aU {
		goto d
	}
	if uint32(d) < uint32(P) {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = int32(uint32(d) >> 5)
	R = aV + Q&134217472 + Q&224
	bv = *(*int64)(unsafe.Add(a, uint32(R)))
	bw = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if bv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bw^-1) == 0 {
		goto d
	}
s:
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(d)>>9)))) = uint8(aX)
d:
	aY = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = W
	aZ = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if S == aZ {
		goto f
	}
	if uint32(d) < uint32(S) {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	T = int32(uint32(d) >> 5)
	U = a0 + T&134217472 + T&224
	bx = *(*int64)(unsafe.Add(a, uint32(U)))
	by = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(by^-1) == 0 {
		goto f
	}
t:
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(d)>>9)))) = uint8(a2)
f:
	a3 = Fn2579(m, G+7, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(a3)
	ae = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn1121(m, b+352, b+112, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if a6 != 6 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = 2
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = 4506417125916672
	bB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	Fn2575(m, 1049216, 0, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	Fn2575(m, 1049216, 1, b+64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = 2
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	ag = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto i
k:
	av = Fn2503(m, u, 37)
	a = m.M
	c = av
	goto l
p:
	aP = Fn2503(m, I, 37)
	a = m.M
	d = aP
	goto q
}
func Fn1299(m *base.Module, l0 float64, l1 float64) float64 {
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
	aj = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	C = base.F64_add(base.F64_mul(ai, aj), float64(-1))
	aF = 0
	ak = *(*float64)(unsafe.Add(a, _consts[90]))
	al = base.F64_mul(C, ak)
	am = base.F64_mul(C, al)
	S = 52
	an = base.F64_convert_i64_s(r >> (uint(S) % 64))
	aJ = *(*float64)(unsafe.Add(a, _consts[91]))
	aK = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	ao = base.F64_add(base.F64_mul(an, aJ), aK)
	ap = base.F64_mul(aj, base.F64_sub(base.F64_reinterpret_i64(R), ai))
	d = base.F64_add(C, ap)
	D = base.F64_add(ao, d)
	E = base.F64_add(am, D)
	aq = base.F64_mul(ak, d)
	aL = *(*float64)(unsafe.Add(a, _consts[93]))
	aM = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	F = base.F64_mul(d, aq)
	aN = *(*float64)(unsafe.Add(a, _consts[95]))
	aO = *(*float64)(unsafe.Add(a, _consts[96]))
	aP = *(*float64)(unsafe.Add(a, _consts[97]))
	aQ = *(*float64)(unsafe.Add(a, _consts[98]))
	aR = *(*float64)(unsafe.Add(a, _consts[99]))
	aS = *(*float64)(unsafe.Add(a, _consts[100]))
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
	aH = Fn1296(m, 0, float64(3.105036184601418e+231))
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
	aI = Fn1296(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return aI
e:
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[101]))
	at = *(*float64)(unsafe.Add(a, _consts[102]))
	au = base.F64_add(base.F64_mul(I, aV), at)
	av = base.F64_sub(au, at)
	aW = *(*float64)(unsafe.Add(a, _consts[103]))
	aX = *(*float64)(unsafe.Add(a, _consts[104]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ah), H), base.F64_mul(l1, base.F64_add(base.F64_add(ar, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(av, aW), base.F64_add(base.F64_mul(av, aX), I)))
	J = base.F64_mul(i, i)
	aY = *(*float64)(unsafe.Add(a, _consts[105]))
	aZ = *(*float64)(unsafe.Add(a, _consts[106]))
	a0 = *(*float64)(unsafe.Add(a, _consts[107]))
	a1 = *(*float64)(unsafe.Add(a, _consts[108]))
	s = base.I64_reinterpret_f64(au)
	ac = base.I32_wrap_i64(s) << 4 & 2032
	a2 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[109])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, aY), aZ)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a0), a1)), base.F64_add(a2, i)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[110])))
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
	aT = Fn1296(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aT
l:
	as = float64(-1)
	goto m
F:
	aU = Fn1296(m, f, float64(3.105036184601418e+231))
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
func Fn1330(m *base.Module) int32 {
	b := m.M
	var J, a, e, K, L, c, N, d, f, g, h, O, P, Q, R, S int32
	var T, U, V, W, X, Y, i int32
	var j, k, l, n, o, Z, p, q, r, s, aa, ab, t, u, v, w int64
	var ac, ad, x, y, z, A, ae, af, B, C, D, E, ag, ah, F, G int64
	var ai, aj, ak, al, H, I, am, an, ao, ap int64
	_ = U
	J = m.G0
	a = J - 576
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[111]))
	if e != 0 {
		i = e
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[5]))
	L = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	c = Fn2481(m, L, 7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = K + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977169408
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[111])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(c)
	j = 4674314200745508864
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = j
	k = 4678829895000784896
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	Z = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = k
	Fn1312(m, a+512, a+320, a+304, a+288, 10)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 4676077817396461568
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = q
	r = 4678827695977529344
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = s
	aa = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ab
	Fn1312(m, a+512, a+272, a+256, a+240, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 4676080016419717120
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	v = 4678828795489157120
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = w
	ac = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ad
	Fn1312(m, a+512, a+224, a+208, a+192, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = y
	z = 4678832094024040448
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	ae = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = af
	Fn1312(m, a+512, a+176, a+160, a+144, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = 4675932681861595136
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = C
	D = 4678830994512412672
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	ag = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	Fn1312(m, a+512, a+128, a+112, a+96, 10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = 4625196817309499392
	T = *(*int32)(unsafe.Add(b, _consts[112]))
	if T != 0 {
		goto e
	}
	U = Fn1329(m)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = F
	G = 4678152595838074880
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = G
	ai = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	Fn1312(m, a+512, a+80, a+64, a+48, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = 4674626462047797248
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = I
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	am = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	ao = *(*int64)(unsafe.Add(b, _consts[113]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	ap = *(*int64)(unsafe.Add(b, _consts[114]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ap
	Fn1312(m, a+512, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[111]))
	i = Y
b:
	m.G0 = a + 576
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, B, C, D, E, F, h, i, j, k, G, e, l, n, H, I int64
	var J, K, o, p, L, N, q, r, O, P, Q, R, s, S, T, t int64
	var u, U, V, W, X, Y, Z int64
	var aa, b, ab, v, ac, ad, ae, af, ag, f, w, ah, ai, aj, ak, al int32
	var am, g, x, an int32
	var y, ao, c, ap, aq, z, A, ar, as float64
	d = 0
	aa = m.G0
	b = aa - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	v = Fn2481(m, ab, 42)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 42
	y = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto g
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ag+v))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != w) == w {
		goto c
	}
	l = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1090(m, b+352, b+192, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aq, float64(0)) != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1129(m, l0, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	p = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn1139(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1312(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 42
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(s+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
b:
	m.G0 = b + 368
	return
a:
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B&4294967167 != 67 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	i = h + -1
	if 3 < uint64(i) {
		goto f
	}
	switch base.I32_wrap_i64(i) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	j = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(j) {
		goto l
	}
	k = j
m:
	e = k
	goto d
i:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn982(m, b+272, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
f:
	e = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	G = Fn2603(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = G
	goto d
l:
	k = 9221120237041090560
	goto m
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ar) == 57696 {
		goto b
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1139(m, b+352, b+48, b+32, 132808088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != x) == x {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1148(m, b+320, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	if s == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	al = Fn2487(m, b+64)
	a = m.M
	if al == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn1373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, B, C, D, E, F, h, i, j, k, G, e, l, n, H, I int64
	var J, K, o, p, L, N, q, r, O, P, Q, R, s, S, T, t int64
	var u, U, V, W, X, Y, Z int64
	var aa, b, ab, v, ac, ad, ae, af, ag, f, w, ah, ai, aj, ak, al int32
	var am, g, x, an int32
	var y, ao, c, ap, aq, z, A, ar, as float64
	d = 0
	aa = m.G0
	b = aa - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	v = Fn2481(m, ab, 47)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 47
	y = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto g
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ag+v))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != w) == w {
		goto c
	}
	l = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1090(m, b+352, b+192, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aq, float64(0)) != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1129(m, l0, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	p = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn1139(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1312(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 47
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(s+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
b:
	m.G0 = b + 368
	return
a:
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B&4294967167 != 67 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	i = h + -1
	if 3 < uint64(i) {
		goto f
	}
	switch base.I32_wrap_i64(i) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	j = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(j) {
		goto l
	}
	k = j
m:
	e = k
	goto d
i:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn982(m, b+272, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
f:
	e = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	G = Fn2603(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = G
	goto d
l:
	k = 9221120237041090560
	goto m
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ar) == 57704 {
		goto b
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1139(m, b+352, b+48, b+32, 132808088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != x) == x {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1148(m, b+320, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	if s == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	al = Fn2487(m, b+64)
	a = m.M
	if al == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var ca, aS, aT, aU, aV int32
	var j, cb, T, k, aW, U, aX, l float64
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
l:
	n = G << 2
	if uint32(n) < 8193 {
		goto m
	}
	bf = m.G0
	e = bf - 32
	m.G0 = e
	o = n
f:
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	if bg != 0 {
		goto n
	}
	Fn2505(m)
	a = m.M
	goto f
e:
	if base.F64_lt(j, float64(0)) != 0 {
		goto o
	}
	at = 2147483647
p:
	if base.F64_ne(j, j) != 0 {
		goto q
	}
	au = at
r:
	G = au
	goto l
o:
	at = -2147483648
	goto p
q:
	au = 0
	goto r
b:
	aw = 2147483647
	if uint32(q) < uint32(aw) {
		goto s
	}
	P = aw
t:
	bN = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	if n == bN {
		goto u
	}
	base.MemoryFill(m, r+P, int32(0), n)
u:
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(cb)
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = P
	if c == 0 {
		goto a
	}
	bO = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	if ax == bO {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(a8)
	if uint32(c) < uint32(ax) {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = int32(uint32(c) >> 5)
	az = bP + ay&134217472 + ay&224
	a9 = *(*int64)(unsafe.Add(a, uint32(az)))
	ba = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ba^-1) == 0 {
		goto w
	}
v:
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(c)>>9)))) = uint8(bR)
w:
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
	bT = *(*int32)(unsafe.Add(a, _consts[115]))
	Q = int32(uint32(c) >> 13)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+Q))))
	switch bU + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = r + b2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD < 1 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	T = float64(0)
	S = 0
A:
	d = *(*int64)(unsafe.Add(a, uint32(r+b3+S<<3)))
	if d == -1 {
		goto B
	}
	if 18444492273895866367 < uint64(d) {
		goto C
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
	b4 = Fn1376(m, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto h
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
	Fn2604(m, b+128, b+16, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aU = base.I32_trunc_sat_f64_s(l)
H:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
B:
	aV = S + 1
	if aV != aD {
		T = base.F64_add(T, float64(1))
		S = aV
		goto A
	}
z:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 144
	return
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[70]))))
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
	bq = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	a2 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a2) >> 20)
	br = *(*int32)(unsafe.Add(a, _consts[73]))
	bs = Fn2475(m, br, 16784746, e)
	a = m.M
	Fn1303(m)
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
n:
	bh = 0
	aY = *(*int64)(unsafe.Add(a, _consts[74]))
	aZ = *(*int64)(unsafe.Add(a, _consts[75]))
	W = aY + aZ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	a0 = *(*int64)(unsafe.Add(a, _consts[77]))
	if a0 < 51 {
		B = z
		goto M
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[78]))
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
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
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
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn2524(m, W)
	a = m.M
X:
	if uint32(o) < 8193 {
		goto Y
	}
	bi = Fn2525(m, o, 0)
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[70]))))
	bj = Fn2523(m, H)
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
j:
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	if bA != 0 {
		goto Z
	}
	Fn2505(m)
	a = m.M
	goto j
aa:
	q = O
	goto b
ab:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	a7 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a7) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[73]))
	bM = Fn2475(m, bL, 16784746, h)
	a = m.M
	Fn1303(m)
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
	a3 = *(*int64)(unsafe.Add(a, _consts[74]))
	a4 = *(*int64)(unsafe.Add(a, _consts[75]))
	af = a3 + a4
	C = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	a5 = *(*int64)(unsafe.Add(a, _consts[77]))
	if a5 < 51 {
		E = C
		goto ad
	}
	a6 = *(*int64)(unsafe.Add(a, _consts[78]))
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
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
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
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn2524(m, af)
	a = m.M
ao:
	if uint32(p) < 8193 {
		goto ap
	}
	bC = Fn2525(m, p, 0)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[70]))))
	bD = Fn2523(m, L)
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
		goto j
	}
	goto ac
s:
	P = q
	goto t
k:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>4)))) = uint8(y)
	goto a
y:
	if c&8191 != 0 {
		goto a
	}
	goto k
x:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[116]))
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
		goto k
	}
	goto a
C:
	if d&4398046511104 != 0 {
		aE = b + 128
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
h:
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
i:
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
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ax, b, P, Q, R, q, r, s, t, u, y, S, ay, v, az int32
	var T, z, w, A, aA, aB, U, e, V, f, g, h, j, W, B, l int32
	var n, C, c, D, o, E, X, F, aC, Y, aD, aE, Z, G, H, p int32
	var aa, aF, aG, ab, aH, ac, aI, ad, ae, I, aJ, aK, aL, af, aM, aN int32
	var aO, aP, ag, aQ, aR, J, x, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aS, K, L, aT, aq, ar, N, as, at, aU, O, aV, aW, aX, aY, aZ int32
	var a0, a1 int32
	var au, i, av, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var aw int64
	var bf, k, bg, bh, bi float64
	_, _, _, _, _ = aC, aE, aF, aO, aQ
	d = 0
	ax = m.G0
	b = ax - 160
	m.G0 = b
	P = -1
	Q = d
	R = d
	q = d
	r = d
	s = d
	t = d
	u = d
	y = d
	S = d
j:
	if P == 1 {
		goto k
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	ay = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(bf))))
	k = base.F64_add(base.F64_convert_i32_u(az), float64(-1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == ay {
		goto c
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto c
	}
	w = base.I32_trunc_sat_f64_s(k)
	A = u
l:
	if w < 0 {
		ai = v
		aj = w
		ak = q
		al = r
		am = s
		an = t
		ao = A
		ap = y
		goto d
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	U = aA
	e = v
	V = w
	f = b + 112
	g = b + 96
	h = l2 + 8
	j = A
	W = aB
m:
	l = U
	C = V
	D = r
	E = W
	F = S
	B = l
	n = C
	c = D
	o = E
	X = F
e:
	switch B {
	case 0:
		goto n
	default:
	}
	if X != 0 {
		goto o
	}
	if c == 2147483647 {
		goto p
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = e + base.I32_trunc_sat_f64_u(bg)
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aJ) <= uint32(c) {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(aK) <= uint32(c) {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aL+c<<3)))
	if i != 0 {
		goto q
	}
f:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
a:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
r:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn983(m, b+72, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		K = n
		L = o
		goto b
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = aP + -1
	*(*int32)(unsafe.Add(a, _consts[10])) = ag
	x = ag
g:
	ah = c + -1
	if c <= 0 {
		ai = e
		aj = ah
		ak = f
		al = c
		am = g
		an = h
		ao = j
		ap = x
		goto d
	}
	l = 0
	C = ah
	E = x
	B = l
	n = C
	o = E
	goto e
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 160
	return
b:
	aT = int32(m.ExcTag)
	be = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aT == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
d:
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(bi, float64(0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	Fn2499(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		K = aj
		L = ap
		goto b
	}
	goto s
k:
	U = 1
	e = Q
	V = R
	f = q
	g = s
	h = t
	j = u
	W = y
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	if base.F64_lt(k, float64(0)) != 0 {
		goto w
	}
	T = 2147483647
x:
	if base.F64_ne(k, k) != 0 {
		goto y
	}
	z = T
z:
	w = z
	A = z
	goto l
w:
	T = -2147483648
	goto x
y:
	z = 0
	goto z
n:
	aC = 0
	Y = o + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = Y
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	if o < aD {
		ac = Y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	aE = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if Z <= G {
		aa = G
		goto A
	}
	H = G
B:
	if H != 0 {
		goto C
	}
	p = 8
D:
	if p < Z {
		H = p
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = p
	aa = p
A:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = Fn906(m, aG, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = ab
	if ab != 0 {
		goto E
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = aI + ac*164 + -164
	ae = b + 68
	if ae == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	l = 1
	D = n
	F = 0
	B = l
	c = D
	X = F
	goto e
E:
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = aH
	goto h
C:
	p = H << 1
	goto D
F:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	J = aR + -1
	*(*int32)(unsafe.Add(a, _consts[10])) = J
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(bh, float64(0)) != 0 {
		x = J
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	ba = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bb
	x = J
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_convert_i32_u(c)
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn1121(m, b+120, b+48, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		K = n
		L = o
		goto b
	}
	goto r
q:
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		goto a
	}
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
		af = b + 104
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a
u:
	aq = int32(be)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 68
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if at == 0 {
		goto i
	}
	if as == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if aU == as {
		goto G
	}
	O = 0
H:
	if O != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+156))
		aW = *(*int32)(unsafe.Add(a, uint32(b)+152))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
		aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
		P = O
		Q = aV
		R = K
		q = aZ
		r = a0
		s = aY
		t = aX
		u = aW
		y = L
		S = ar
		goto j
	}
	Fn20(m, N, ar)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	O = at
	goto H
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, w, V, c, x, W, l, X, aN, Y, Z, y, z, aO int32
	var aa, A, ab, ac, B, C, n, ad, aP, ae, e, D, aQ, af, aR, ag int32
	var ah, aS, ai, o, aT, E, F, p, aj, ak, aU, q, G, r, aV, al int32
	var f, am, an, aW, ao, ap, aX, aq, H, aY, aZ, ar, I, as, at, g int32
	var au, a0, a1, J, K, L, a2, av, a3, h, a4, s, i, t, N, O int32
	var P, aw, ax, a5, a6, Q, d, u, R, S, T, ay, az, a7, a8, U int32
	var a9, ba, bb int32
	var j, aA, bc, k, bd float64
	var be, bf, v, bg, aB, aC, aD, bh, bi, bj, aE, aF, aG, aH, bk, aI int64
	var aJ, bl, bm, bn, bo, aK int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM != 72 {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(4.294967295e+09)) != 0 {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn1507(m, b+208, b+96)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if v == 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = base.I32_trunc_sat_f64_u(aA)
	if v != 7 {
		goto m
	}
	if w == 0 {
		goto a
	}
m:
	V = 304
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+304))
	W = x + V
	if x < 4 {
		y = V
		z = 374761393
		goto n
	}
	l = 308
	X = 374761393
o:
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)))
	Y = base.I32_rotl(aN*-1028477379+X, int32(17)) * 668265263
	Z = l + 4
	if Z <= W {
		l = Z
		X = Y
		goto o
	}
	y = l + 0
	z = Y
n:
	if y == W {
		A = z
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aa = -1
	A = base.I32_rotl(aO&int32(int64(aa<<(uint(x<<3)%32))^int64(aa))*-1028477379+z, int32(17)) * 668265263
p:
	if w == 0 {
		goto a
	}
	ab = (int32(uint32(A)>>15) ^ A) * -2048144777
	ac = (int32(uint32(ab)>>13) ^ ab) * -1028477379
	B = int32(uint32(ac)>>16) ^ ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aA
	bg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn1504(m, b+208, b+80)
	a = m.M
	C = c + w
	n = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ad&8 != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = aP * 20
	if ae < 1 {
		goto a
	}
	e = n
r:
	D = c + e
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ != B {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if af == 304 {
		h = e
		goto b
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(D+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(af)
	aC = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	bh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	aR = Fn2594(m, b+16, b)
	a = m.M
	if aR != 0 {
		h = e
		goto b
	}
s:
	ag = e + 20
	if ag < ae+n {
		e = ag
		goto r
	}
a:
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(bd)
	if base.F64_gt(j, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(j)
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	N = t + s
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) <= uint32(i) {
		Q = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(P) <= uint32(i) {
		Q = t
		goto e
	}
	if uint32(O) < uint32(P) {
		goto t
	}
	aw = P
u:
	ax = (aw - i) << 3
	if ax == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	base.MemoryFill(m, t+a5+i<<3, int32(0), ax)
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = a6
e:
	*(*int32)(unsafe.Add(a, uint32(Q+s))) = i
f:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 224
	return
w:
	Fn2501(m, 42, 5152)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 45, 5128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	Fn1126(m, b+208, b+144, b+128, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto f
b:
	if h == 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h)+16)))
	if a4&8 == 0 {
		goto w
	}
	goto a
q:
	if ad&32 == 0 {
		goto x
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	ah = b + 208
	aS = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = *(*float64)(unsafe.Add(a, uint32(b+64)))
	o = ai + base.I32_trunc_sat_f64_u(bc)
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = ai + aT
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+19)))
	p = F & 31
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = int32(1) << (uint(F) % 32)
	if ak < 16 {
		q = aS
		goto g
	}
	if 15 < uint32(p) {
		goto y
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(p) % 32))
z:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto h
	}
	q = base.I32_trunc_sat_f64_s(k)
g:
	G = int32(int64(E) + int64(int32(20)<<(uint(F)%32)))
	if q == 0 {
		goto A
	}
	base.MemoryFill(m, G, int32(0), q)
A:
	if aj < 1 {
		goto B
	}
	r = 0
C:
	aV = *(*int32)(unsafe.Add(a, uint32(E+r*20)))
	al = aV
D:
	f = al & int32(int64(int32(2)<<(uint(p)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto E
	}
	am = 2
	an = G + int32(uint32(f)>>(uint(am)%32))*20 + f<<(uint(am)%32)&12
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if aW != 0 {
		goto i
	}
	ao = r + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	H = ao
F:
	if H != aj {
		r = H
		goto C
	}
B:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(ah))) = aE
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aE
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aZ = aY & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(aZ)
x:
	ar = c + n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+19)))
	as = int32(int64(ar) + int64(int32(20)<<(uint(I)%32)))
	at = B
G:
	g = at & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if int32(1)<<(uint(I)%32) < 32769 {
		goto H
	}
	au = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(as+int32(uint32(g)>>(uint(au)%32))*20+g<<(uint(au)%32)&12)))
	J = a0
I:
	if J == 0 {
		goto a
	}
	K = n + -20 + J*20
	L = c + K
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 != B {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if av == 304 {
		h = K
		goto b
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(av)
	aG = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	bk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	a3 = Fn2594(m, b+48, b+32)
	a = m.M
	if a3 != 0 {
		h = K
		goto b
	}
J:
	at = g + 1
	goto G
h:
	aU = Fn2490(m, k)
	a = m.M
	q = aU
	goto g
y:
	k = base.F64_convert_i32_s(int32(10) << (uint(p) % 32))
	goto z
K:
	aq = r + 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(aq)
	H = aq
	goto F
i:
	al = f + 1
	goto D
E:
	ap = G + f>>3*20 + f<<1&14
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aX == 0 {
		goto K
	}
	goto i
H:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(as+g>>3*20+g<<1&14))))
	J = a1
	goto I
d:
	if base.F64_gt(j, float64(0)) != 0 {
		goto L
	}
	d = 0
M:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	R = u + s
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) <= uint32(d) {
		U = u
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(T) <= uint32(d) {
		U = u
		goto j
	}
	if uint32(S) < uint32(T) {
		goto N
	}
	ay = T
O:
	az = (ay - d) << 3
	if az == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	base.MemoryFill(m, u+a7+d<<3, int32(0), az)
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	U = a8
j:
	*(*int32)(unsafe.Add(a, uint32(U+s))) = d
	goto f
t:
	aw = O
	goto u
L:
	d = -1
	goto M
N:
	ay = S
	goto O
c:
	return
}
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn2607(m, b+240, b+224)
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
	Fn1139(m, b+320, b+208, b+192, 1769632442)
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
	Fn1693(m, l0, b+144, b+128)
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
	y = Fn2607(m, b+112, b+96)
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
	Fn1139(m, b+352, b+80, b+64, -1308455042)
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
	Fn1693(m, b+352, b+16, b)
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
	Fn2501(m, 42, 2456)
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
	Fn1139(m, b+320, b+176, b+160, -1308455042)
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
	Fn1139(m, b+352, b+48, b+32, 1769632442)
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
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2439(m, b+256, b+96, b+80, b+64, b+48, b+32)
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
	aJ = Fn1569(m, b+16, b, c+1)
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
	Fn2501(m, 42, 36384)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2501(m, 42, 36440)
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
	Fn1121(m, b+240, b+160, b+144)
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
	Fn1121(m, b+224, b+128, b+112)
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
func Fn2444(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	var f float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 4294967293 < uint32(b+-40) {
		d = *(*int32)(unsafe.Add(a, _consts[5]))
		f = *(*float64)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(f))+148))
		return e
	}
	Fn2501(m, 42, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2541(m *base.Module, l0 int32) {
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
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	av = int32(uint32(l0) >> 5)
	bS = *(*int64)(unsafe.Add(a, uint32(aS+av&67108608+av&224)))
	if int64(uint64(bS)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, _consts[115]))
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
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = int32(uint32(b) >> 5)
	bU = *(*int64)(unsafe.Add(a, uint32(aC+aD&67108608+aD&224)))
	aE = int32(uint32(b) >> 4)
	r = int64(1) << (uint(base.I64_extend_i32_u(aE)) % 64)
	if bU&r == 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, _consts[115]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[123]))
	if bj == bi {
		goto z
	}
	bW = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if bW&r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = 1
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
	v = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bw = *(*int32)(unsafe.Add(a, _consts[117]))
	if bw != 0 {
		goto F
	}
	Fn2516(m, F, ab)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a0 != 0 {
		goto I
	}
	Fn2516(m, D, P)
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
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[7])))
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
	aX = *(*int32)(unsafe.Add(a, _consts[116]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+K*12)+8))
	L = aY << 13
	goto l
u:
	aV = *(*int32)(unsafe.Add(a, _consts[116]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a6 != 0 {
		goto M
	}
	Fn2516(m, E, e)
	a = m.M
m:
	goto c
I:
	Q = base.I32_trunc_sat_f64_s(D)
	if Q == 0 {
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if Q < 1 {
		goto N
	}
	if !(uint32(Q) < uint32(a1)) {
	}
N:
	a2 = 0
	R = *(*int32)(unsafe.Add(a, _consts[118]))
	S = *(*int32)(unsafe.Add(a, _consts[119]))
	if S == 16 {
		h = R << 4
		a3 = 0
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120]))) = a3
		a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))) = P
		bX = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = D
		*(*int32)(unsafe.Add(a, _consts[118])) = (R + 1) & 15
		Fn2516(m, bX, a4)
		a = m.M
		goto c
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[120]))) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121]))) = P
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[122]))) = D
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
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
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
	U = *(*int32)(unsafe.Add(a, _consts[118]))
	V = *(*int32)(unsafe.Add(a, _consts[119]))
	if V != 16 {
		goto R
	}
	i = U << 4
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))) = e
	bY = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))) = E
	*(*int32)(unsafe.Add(a, _consts[118])) = (U + 1) & 15
	Fn2516(m, bY, a9)
	a = m.M
	goto m
g:
	goto m
R:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120]))) = ba
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[121]))) = e
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[122]))) = E
	goto g
w:
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bH = *(*int32)(unsafe.Add(a, _consts[117]))
	if bH != 0 {
		goto U
	}
	Fn2516(m, H, al)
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
	bg = *(*int32)(unsafe.Add(a, _consts[116]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+j*12)+8))
	X = bh << 13
	goto j
x:
	be = *(*int32)(unsafe.Add(a, _consts[116]))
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
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[116]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[117]))
	if bC != 0 {
		goto Z
	}
	Fn2516(m, G, f)
	a = m.M
o:
	goto b
F:
	ac = base.I32_trunc_sat_f64_s(F)
	if ac == 0 {
	}
	bx = *(*int32)(unsafe.Add(a, _consts[7]))
	if ac < 1 {
		goto aa
	}
	if !(uint32(ac) < uint32(bx)) {
	}
aa:
	by = 0
	ad = *(*int32)(unsafe.Add(a, _consts[118]))
	ae = *(*int32)(unsafe.Add(a, _consts[119]))
	if ae == 16 {
		n = ad << 4
		bz = 0
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120]))) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121]))) = ab
		bZ = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[122]))) = F
		*(*int32)(unsafe.Add(a, _consts[118])) = (ad + 1) & 15
		Fn2516(m, bZ, bA)
		a = m.M
		goto b
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[120]))) = bB
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[121]))) = ab
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[122]))) = F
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
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[118]))
	ah = *(*int32)(unsafe.Add(a, _consts[119]))
	if ah != 16 {
		goto ae
	}
	o = ag << 4
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120]))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121]))) = f
	b0 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[122]))) = G
	*(*int32)(unsafe.Add(a, _consts[118])) = (ag + 1) & 15
	Fn2516(m, b0, bF)
	a = m.M
	goto o
h:
	goto o
ae:
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[120]))) = bG
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121]))) = f
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[122]))) = G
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
	bN = *(*int32)(unsafe.Add(a, _consts[117]))
	if bN != 0 {
		goto ag
	}
	Fn2516(m, I, g)
	a = m.M
p:
	goto d
U:
	am = base.I32_trunc_sat_f64_s(H)
	if am == 0 {
	}
	bI = *(*int32)(unsafe.Add(a, _consts[7]))
	if am < 1 {
		goto ah
	}
	if !(uint32(am) < uint32(bI)) {
	}
ah:
	bJ = 0
	an = *(*int32)(unsafe.Add(a, _consts[118]))
	ao = *(*int32)(unsafe.Add(a, _consts[119]))
	if ao == 16 {
		p = an << 4
		bK = 0
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120]))) = bK
		bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121]))) = al
		b1 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[122]))) = H
		*(*int32)(unsafe.Add(a, _consts[118])) = (an + 1) & 15
		Fn2516(m, b1, bL)
		a = m.M
		goto d
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = ao + 1
	ap = (an + ao) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[120]))) = bM
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[121]))) = al
	*(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[122]))) = H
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
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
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
	aq = *(*int32)(unsafe.Add(a, _consts[118]))
	ar = *(*int32)(unsafe.Add(a, _consts[119]))
	if ar != 16 {
		goto al
	}
	q = aq << 4
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121]))) = g
	b2 = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))) = I
	*(*int32)(unsafe.Add(a, _consts[118])) = (aq + 1) & 15
	Fn2516(m, b2, bQ)
	a = m.M
	goto p
i:
	goto p
al:
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = ar + 1
	as = (aq + ar) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[120]))) = bR
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[121]))) = g
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[122]))) = I
	goto i
}
func Fn2597(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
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
	bh = Fn2596(m, l0, b+168, b+164)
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
	br = Fn2464(m, b+128, 32, 16784483, an)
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
	Fn1658(m, ar, 0)
	a = m.M
	as = 1
	Fn1661(m, e, ar, as, as)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(e)))
	bf = Fn2664(m, bN, bM)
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
	bu = Fn2464(m, b+96, 24, 16784256, ay)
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
	aE = 16784919
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	L = 16
	aF = b + L
	by = m.G0
	N = by - L
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aF
	bz = Fn2464(m, b+64, 32, 16784284, aF)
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
	Fn1658(m, aH, 0)
	a = m.M
	aI = 1
	Fn1661(m, f, aH, aI, aI)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(f)))
	b0 = Fn2664(m, bV, bU)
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
	bC = Fn2464(m, b+128, 32, 16784477, b)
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
	aE = 16784551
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
func Fn2655(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
