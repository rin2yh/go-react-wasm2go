package p70

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p69"
	"math"
	"unsafe"
)

func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, aa, b, q, z, f, g, h, r, A, ab, ac, ad, ae, c, af int32
	var ag, ah, ai, aj, ak, al, l, n, o, am, an, ao, ap, B, C, aq int32
	var ar, D, s, t, p, E, as, at, F, au, G, av, H, I, i, e int32
	var j, d, J, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var u, v, w, aJ, K, L, x, N, O, aK, y, aL, aM, aN, aO, aP int32
	var P, aQ, aR, aS, aT, Q, R, aU, aV, aW, aX, S, aY, aZ, T, a0 int64
	var a1, a2, a3, a4, a5, U, a6, a7, a8, a9, ba, bb, bc, V, W, X int64
	var bd, be, bf, bg, bh, bi, Y, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var Z, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB float64
	_, _, _, _ = ar, as, aA, aC
	k = 0
	aa = m.G0
	b = aa - 6688
	m.G0 = b
	q = 33030144
	z = -1
	f = k
	g = k
	h = k
	r = k
	A = k
k:
	if z == 1 {
		i = f
		e = g
		j = h
		d = r
		J = A
		goto c
	}
	if uint32(q) <= uint32(b+432) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+432)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	Fn1427(m, b+432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ad
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	c = ae + l1
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = 4681198243047014400
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	Fn3723(m, l1)
	a = m.M
	if uint32(q) <= uint32(b+2544) {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+2544)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	Fn1427(m, b+2544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	aQ = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	Fn3806(m, b+2528, b+240, 84560, 1422368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	Fn3806(m, b+2512, b+224, 84576, 1422440)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Q
	R = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	Fn2464(m, b+2480, b+208, b+192, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	Fn913(m, b+344, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	bu = *(*float64)(unsafe.Add(a, uint32(c)+904))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bu
	l = b + 408
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l
	n = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = n
	o = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn3806(m, b+328, b+160, 85736, 1423664)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+328))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	bw = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bv
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	bx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bx
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	Fn3694(m, 42, 85048)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 6688
	return
m:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto b
n:
	if Y == 0 {
		goto o
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto b
a:
	aJ = int32(m.ExcTag)
	bp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aJ == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if J != 0 {
		goto r
	}
	by = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = by
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(e))) = a5
	if uint32(q) <= uint32(b+4624) {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+4624)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	Fn1427(m, b+4624)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	Fn914(m, b+4608, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = U
	bz = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bz
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn1255(m, b+296, l1, b+112, b+96, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aB + -1
	bb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 2
s:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	bA = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bA
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn1559(m, b+312, b+144, 85736, b+128, 1423736, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[21]))
	if B < aq {
		G = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	ar = 0
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	if D <= s {
		E = s
		goto u
	}
	t = s
v:
	if t != 0 {
		goto w
	}
	p = 8
x:
	if p < D {
		t = p
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = p
	E = p
u:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[22]))
	F = Fn1423(m, at, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[22])) = F
	if F != 0 {
		goto y
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	H = av + G*164 + -164
	I = b + 260
	if I == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	i = n
	e = l
	j = o
	d = c
	J = 0
	goto c
y:
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	G = au
	goto h
w:
	p = t << 1
	goto x
z:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aD + -1
	V = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn1559(m, b+264, b+64, 85736, b+48, 1423808, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if aG != 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	bh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	Fn3692(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
A:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+380))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aI != 2 {
		goto n
	}
	if Y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	bj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	u = b + 32
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto i
	}
	if v&2147483519 == 67 {
		goto i
	}
	bB = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bB) != 0) != 0 {
		w = u
		goto B
	}
i:
	w = b + 16
B:
	bn = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto b
p:
	K = int32(bp)
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	x = *(*int32)(unsafe.Add(a, uint32(K)))
	N = b + 260
	O = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if O == 0 {
		goto j
	}
	if N == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if aK == N {
		goto C
	}
	y = 0
D:
	if y != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		aM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		z = y
		f = aN
		g = aO
		h = aM
		r = aL
		A = L
		goto k
	}
	Fn21(m, x, L)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	y = O
	goto D
o:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, j, k, h, g, P, Q, R, S, d, T, l, U int32
	var n, V, W, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, o, al, p, am, an, ao, ap, aq, ar, as, at, au, q, av int32
	var r, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP int32
	var c, aQ, aR, aS, aT, aU, aV, i, aW, aX, f, s, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, u, bl, bm, bn, v, w, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, x, by, bz, bA, bB, bC, bD, y, z, A, B, bE int64
	var bF, C, D, bG, bH, bI, bJ, bK, bL, E, F, bM, bN, G int64
	var bO, H, I, bP, bQ, J, K float64
	_ = ad
	L = m.G0
	b = L - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+704)) < 131073 {
		goto d
	}
	Fn1427(m, b+704)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[26]))))
	h = j * 12
	g = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if uint32(P) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = g + k
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	R = 37
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(R)
	d = g
h:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(T+d))) = l1
	l = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	n = U + d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(l)
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(V+d)+4)) = 1
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	Fn3806(m, b+672, b+496, 121952, 1235960)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	e = d + X
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
	Fn534(m, b+688, Y, b+480)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aa != 7 {
		goto i
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto b
	}
i:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	Fn364(m, b+656, b+464)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = H
	i = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto j
	}
	Fn3723(m, d)
	a = m.M
j:
	if i&4294967295 != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(H) == 0 {
		goto b
	}
k:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	Fn3806(m, b+560, b+448, 86328, 1236032)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	I = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ad = base.B2i32(f != 1)
	if f != 1 {
		goto e
	}
	if base.F64_ne(I, float64(13)) != 0 {
		goto e
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	Fn365(m, b+688, b+432)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if af != 7 {
		goto l
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bP) == 0 {
		goto b
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto m
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	Fn1559(m, b+640, b+416, 158600, b+400, 1236104, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	Fn3806(m, b+560, b+384, 161912, 1236392)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a7
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[30]))
	o = Fn3674(m, aj, 6)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	p = o + al
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1108
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(o)
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	Fn370(m, b+560, am, b+368, b+352)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2752
	return
a:
	return
g:
	S = Fn3696(m, k, 37)
	a = m.M
	d = S
	goto h
n:
	Fn3694(m, 42, 85048)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto n
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	Fn1559(m, b+560, b+16, 158600, b, 1237832, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
o:
	Fn3694(m, 42, 85048)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3694(m, 42, 85048)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 85048)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if f != 1 {
		goto f
	}
	if base.F64_ne(I, float64(31)) != 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	Fn366(m, b+688, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ap != 7 {
		goto q
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bQ) == 0 {
		goto b
	}
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto p
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	Fn1559(m, b+640, b+320, 158600, b+304, 1237112, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	Fn3806(m, b+560, b+288, 161912, 1237184)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bk
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[30]))
	q = Fn3674(m, at, 6)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	r = q + av
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1109
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(q)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	Fn370(m, b+560, aw, b+272, b+256)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
f:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	w = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	ay = Fn3804(m, b+240, b+224)
	a = m.M
	if ay == 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	Fn3806(m, b+640, b+208, 147208, 1237256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	Fn3806(m, b+624, b+192, 91560, 1237328)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	Fn3806(m, b+608, b+176, 149152, 1237400)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	Fn3806(m, b+592, b+160, 155504, 1237472)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(x+-1) {
		goto r
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+592))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
s:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	Fn3806(m, b+560, b+128, 86328, 1237544)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	A = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	aF = Fn3804(m, b+112, b+96)
	a = m.M
	if aF == 0 {
		goto t
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	Fn3806(m, b+560, b+80, 147208, 1237616)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn3806(m, b+576, b+64, 96992, 1237688)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
u:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aI == 0 {
		goto o
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn1559(m, b+560, b+48, 158600, b+32, 1237760, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
r:
	if x == 0 {
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	aD = Fn3680(m, b+144)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 0
	goto u
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, b, U, V, W, h, d, X, Y, Z, k, aa, ab, ac, ad, l int32
	var n, ae, af, ag, ah, o, p, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, q, at, au, av, aw, ax int32
	var c, ay, az, r, aA, aB, aC, aD, aE, aF, aG, aH, aI, s, aJ, t int64
	var aK, u, aL, aM, aN, v, aO, aP, w, aQ, aR, aS, aT, aU, x, aV int64
	var aW, y, aX, aY, z, aZ, a0, A, a1, a2, B, a3, i, a4, a5, C int64
	var D, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, E, F, G, bh int64
	var H, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, I int64
	var bv, bw, bx, by, J, f, K, bz, bA, L, g, N, e, O, bB, P float64
	var j, Q, bC, bD, bE, bF, R, S, bG, bH float64
	T = m.G0
	b = T - 4848
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+752)) < 131073 {
		goto d
	}
	Fn1427(m, b+752)
	a = m.M
	V = m.ExcPending
	if V != 0 {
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
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	W = 0
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	d = h + l1
	X = Fn3786(m, b+496, 99032, 5)
	a = m.M
	if X == W {
		goto g
	}
	bv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bv
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	aA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	Fn3806(m, b+720, b+480, 157944, 1650248)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	Fn2464(m, b+608, b+464, b+448, b+432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	k = 0
	aa = Fn3786(m, b+416, k, k)
	a = m.M
	if aa != 0 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bw
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	Fn3806(m, b+672, b+400, 99032, 1650320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = t
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aK
	u = t & 4294967295
	if u != 72 {
		goto h
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l4)))
	ac = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bx))))
	J = base.F64_convert_i32_u(ac)
	l = 1
i:
	n = l & base.F64_eq(J, float64(1))
	if n == 1 {
		goto j
	}
	f = base.F64_convert_i32_u(n)
k:
	K = float64(0)
	if base.F64_gt(f, K)|base.F64_lt(f, K) != 0 {
		e = f
		goto e
	}
	if u != 72 {
		goto l
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bz))))
	o = 1
	L = base.F64_convert_i32_u(ag)
m:
	p = o & base.F64_eq(L, float64(2))
	if p == 1 {
		goto n
	}
	g = base.F64_convert_i32_u(p)
o:
	N = float64(0)
	if base.F64_gt(g, N)|base.F64_lt(g, N) != 1 {
		e = g
		goto e
	}
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	Fn2471(m, b+528, b+256, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	al = Fn3786(m, b+224, 177360, 20)
	a = m.M
	e = base.F64_convert_i32_s(al)
e:
	O = float64(0)
	if base.F64_gt(e, O)|base.F64_lt(e, O) == 0 {
		j = e
		goto p
	}
	bB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bB
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn478(m, b+2800, b, b+208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = P
	if 1 < uint64(i+-1) {
		goto q
	}
	j = P
p:
	Q = float64(0)
	if base.F64_gt(j, Q)|base.F64_lt(j, Q) != 1 {
		goto c
	}
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto r
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
s:
	m.G0 = b + 4848
	return
a:
	return
t:
	Fn3694(m, 42, 85048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bb
	bE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bE
	bF = *(*float64)(unsafe.Add(a, uint32(l4)))
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 33030144 <= uint32(b+2800) {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+2800)) < 131073 {
		goto f
	}
	Fn1427(m, b+2800)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	as = Fn3786(m, b+128, 125016, 5)
	a = m.M
	if as == 0 {
		goto u
	}
	F = 195
	S = float64(120504)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	bG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bG
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	bh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	Fn3806(m, b+2800, b+96, 157944, 1650464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bH
	H = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	Fn2464(m, b+672, b+80, b+64, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn2466(m, b+2800, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
h:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn2465(m, b+2800, b+384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	by = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	J = by
	l = base.B2i32(aN == 1)
	goto i
j:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	aO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	Fn2471(m, b+592, b+368, b+352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	af = Fn3786(m, b+336, 177360, 20)
	a = m.M
	f = base.F64_convert_i32_s(af)
	goto k
l:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	Fn2465(m, b+2800, b+320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	o = base.B2i32(aU == 1)
	L = bA
	goto m
n:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	Fn2471(m, b+560, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	aj = Fn3786(m, b+272, 177408, 21)
	a = m.M
	g = base.F64_convert_i32_s(aj)
	goto o
c:
	bC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bC
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	bD = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bD
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	Fn474(m, b+624, b, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if C == 0 {
		goto t
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn1559(m, b+2800, b+160, 99032, b+144, 1650392, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	if i == 0 {
		goto c
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	an = Fn3680(m, b+192)
	a = m.M
	if an != 0 {
		goto b
	}
	goto c
u:
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	q = Fn3786(m, b+112, 114072, 3)
	a = m.M
	if q != 0 {
		goto w
	}
	R = bF
x:
	if q != 0 {
		goto y
	}
	E = bc
z:
	F = E
	S = R
	goto v
w:
	R = float64(114056)
	goto x
y:
	E = 195
	goto z
r:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto s
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, B, C, D, ak, al, am, E, F, t, j int32
	var an, ao, ap, aq, h, ar, G, k, H, I, as, at, l, J, n, K int32
	var o, au, av, aw, ax, ay, L, e, az, aA, aB, N, aC, aD, aE, aF int32
	var aG, O, aH, aI, aJ, P, Q, u, p, aK, aL, aM, i, q, R, S int32
	var aN, aO, aP, aQ int32
	var c, aR, aS, aT, aU, aV, aW, aX, r, aY, aZ, a0, a1, a2, a3, T int64
	var v, a4, a5, U, a6, a7, a8, a9, ba, f, bb, w, V, bc, bd, x int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var W, X, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, Y int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, Z int64
	var g, aa, y, ab, s, ac, z, bU, d, bV, bW, ad, bX, A, bY, bZ float64
	var ae float64
	_ = au
	af = m.G0
	b = af - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+608)) < 131073 {
		goto e
	}
	Fn1427(m, b+608)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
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
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	Fn3806(m, b+592, b+432, 141608, 1150280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aT == 1 {
		B = b + 592
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	Fn1523(m, b+2656, b+416)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = b + 2656
l:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
n:
	if D&4194048 == 0 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	Fn3806(m, b+2656, b+400, 141624, 1150352)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	s = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = s
	if base.I32_wrap_i64(r) != 7 {
		z = s
		v = r
		goto g
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		z = s
		v = r
		goto g
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[26]))))
	t = E * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	an = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	if uint32(an) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = j + F
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = 72
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>4)))) = uint8(ap)
	h = j
p:
	ar = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	k = G + h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	H = h + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	base.MemoryFill(m, G+H, int32(0), int32(32))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(am+h))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(h)
	as = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if as == I {
		goto q
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	Fn1559(m, b+2656, b+384, 141624, b+368, 1150424, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ac
	z = ac
	v = T
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = base.I32_trunc_sat_f64_u(bU)
	n = l + J
	K = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	au = base.B2i32(o != 72)
	d = float64(0)
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	if o != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(av)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = d
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if a6 != U {
		goto u
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_lt(d, bV) != 0 {
		goto h
	}
f:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2672
	return
a:
	return
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		C = 0
		goto v
	}
	aa = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aa)), g)
	if base.F64_lt(y, float64(0)) != 0 {
		goto w
	}
	ab = y
x:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
v:
	D = C
	goto n
w:
	ab = base.F64_add(y, aa)
	goto x
q:
	Fn3694(m, 42, 85048)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aq = Fn3696(m, F, 72)
	a = m.M
	h = aq
	goto p
s:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	Fn2465(m, b+560, b+352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto t
h:
	if o != 72 {
		goto y
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	e = base.I32_trunc_sat_f64_u(d)
z:
	if 2147483646 < uint32(e) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(az) <= uint32(e) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aA) <= uint32(e) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+aB+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto A
	}
	A = base.F64_reinterpret_i64(f)
	x = 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = A
c:
	W = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	Fn2472(m, b+464, b+192, b+176)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	bw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+464))
	O = base.B2i32(bw == 1) & base.F64_eq(bY, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(O)
	if O != 1 {
		goto d
	}
	if v&4294967295 != 72 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(z))+12))
	if aH == 0 {
		goto C
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	Fn3806(m, b+512, b+96, 88560, 1150496)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	Fn2464(m, b+2656, b+80, b+64, b+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
d:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ae = base.F64_add(bZ, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l1))) = ae
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	d = ae
	goto r
u:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	ax = Fn3800(m, b+336, b+320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != -1 {
		goto f
	}
	goto h
y:
	if o&-129 != 67 {
		goto D
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	Fn1679(m, b+2656, b+272, b+256)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	goto c
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto E
	}
	L = 0
F:
	e = L
	goto z
E:
	L = -1
	goto F
j:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	Fn2471(m, b+544, b+240, b+224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(J)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	Fn2157(m, b+2656, b+208, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	A = bX
	x = bd
	goto k
A:
	if f&4398046511104 == 0 {
		goto G
	}
	N = b + 2656
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ad = bW
	w = bb
H:
	if base.I32_wrap_i64(w) != 0 {
		A = ad
		x = w
		goto k
	}
	goto b
G:
	ad = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	w = int64(uint64(f)>>43) & 255
	goto H
D:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	Fn2471(m, b+2656, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	goto c
B:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	Fn3806(m, b+496, b+160, 88560, 1671920)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	Fn2464(m, b+2656, b+144, b+128, b+112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
C:
	P = 72
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[26]))))
	u = K * 12
	p = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	if uint32(aK) <= uint32(p) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27]))) = p + Q
	aL = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(p)>>4)))) = uint8(P)
	i = p
J:
	q = l + i
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	R = 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i + R
	S = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	bF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	Fn3768(m, i, S, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	bH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	Fn1774(m, b+2656, b+R, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
I:
	aM = Fn3696(m, Q, P)
	a = m.M
	i = aM
	goto J
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var J, a, K, L, N, o, e, O, P, Q, R, S, T, U, V, W int32
	var p, X, q, Y, r, Z, aa, ab, ac, ad, s, ae, af, ag, ah, t int32
	var ai, aj, ak int32
	var d, al, am, g, h, u, an, ao, ap, v, w, f, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, y int64
	var z, aI, aJ, c, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, A, aU int64
	var aV, aW, aX, B, aY, aZ, a0, a1, a2, a3, i, a4, a5, a6, j, a7 int64
	var a8, a9, k, ba, bb, bc, bd, be, bf, bg, C, D, bh, bi, bj, bk int64
	var l, bl, E int64
	var bm, n, bn, bo, F, G, bp, H, bq, br, I float64
	_ = O
	J = m.G0
	a = J - 2736
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto h
	}
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(K-(a+688)) < 131073 {
		goto h
	}
	Fn1427(m, a+688)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d
	al = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = am
	Fn3806(m, a+608, a+480, 150808, 1483424)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = g
	bm = *(*float64)(unsafe.Add(b, uint32(a)+608))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = bm
	if g == 0 {
		goto c
	}
	n = *(*float64)(unsafe.Add(b, uint32(l2)))
	o = base.I32_trunc_sat_f64_u(n)
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	e = base.I32_wrap_i64(h)
	O = base.B2i32(e&-129 == 67)
	u = g
k:
	if u != 7 {
		goto l
	}
	bn = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto c
	}
l:
	an = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ao
	Fn3806(m, a+608, a+464, 96928, 1483496)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if ap != 1 {
		goto f
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.F64_ne(bo, float64(1)) != 0 {
		goto f
	}
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	w = 4686003108860395520
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = v
	Fn1978(m, a+656, a+448, -1907177079)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f
	aq = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = at
	Fn2464(m, a+640, a+432, a+416, a+400)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = av
	Fn3806(m, a+624, a+384, 122544, 1483568)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ax
	T = Fn3786(m, a+368, 206664, 5)
	b = m.M
	if T == 0 {
		goto f
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = az
	Fn612(m, a+656, l1, a+352)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(x+-1) {
		goto m
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+656))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto g
	}
i:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aF
	p = 0
	X = *(*int32)(unsafe.Add(b, _consts[30]))
	q = Fn3674(m, p, 6)
	b = m.M
	Y = *(*int32)(unsafe.Add(b, _consts[5]))
	r = q + Y
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(r))) = X + 989
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(q)
	aG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aH
	Fn3806(m, a+544, a+304, 174872, 1483784)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = y
	aI = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aJ
	Fn3806(m, a+592, a+288, 174872, 1483856)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	aK = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	Fn488(m, a+544, l1, a+272, a+256, a+240, a+224, a+208, a+192, a+176)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	m.G0 = a + 2736
	return
a:
	return
f:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aT
	Fn3806(m, a+608, a+160, 150808, 1483928)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if A == 0 {
		goto j
	}
	if A != 7 {
		goto n
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.I32_trunc_sat_f64_u(bp) == 0 {
		goto j
	}
n:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aV
	Fn3806(m, a+608, a+144, 150808, 1484000)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aX
o:
	l = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = l
	bl = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bl
	if l != 0 {
		u = l
		goto k
	}
	goto c
g:
	aC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aD
	Fn612(m, a+656, l1, a+320)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
m:
	if x == 0 {
		goto g
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aB
	V = Fn3680(m, a+336)
	b = m.M
	if V != 0 {
		goto i
	}
	goto g
j:
	H = *(*float64)(unsafe.Add(b, uint32(a)+672))
	B = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if B != 1 {
		goto p
	}
	if h != 1 {
		goto d
	}
	if base.F64_eq(H, n) != 0 {
		goto c
	}
d:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a3
	Fn3806(m, a+608, a+96, 161648, 1484072)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a4
	if i == 0 {
		goto q
	}
	if i != 7 {
		goto b
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+656))
	if base.I32_trunc_sat_f64_u(bq) != 0 {
		goto b
	}
q:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a6
	Fn3806(m, a+608, a+80, 149176, 1484144)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = j
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a7
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto r
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+640))
	if base.I32_trunc_sat_f64_u(br) == 0 {
		goto b
	}
r:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a9
	Fn3806(m, a+608, a+64, 149176, 1484216)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = k
	ba = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ba
	I = *(*float64)(unsafe.Add(b, uint32(a)+640))
	if k != 1 {
		goto s
	}
	if h != 1 {
		goto e
	}
	if base.F64_eq(I, n) != 0 {
		goto b
	}
e:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bg
	Fn3806(m, a+608, a+16, 149176, 1484288)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = C
	goto d
p:
	s = base.I32_wrap_i64(B)
	if s&-129 != 67 {
		goto t
	}
	if e&-129 == 67 {
		goto u
	}
t:
	if s != e {
		goto d
	}
	if base.I32_trunc_sat_f64_u(H) == o {
		goto c
	}
	goto d
u:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a1
	ae = Fn3787(m, a+128, a+112)
	b = m.M
	if ae != 0 {
		goto c
	}
	goto d
b:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a))) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bi
	Fn3806(m, a+608, a, 161648, 1484360)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bk
	goto o
s:
	t = base.I32_wrap_i64(k)
	if t&-129 != 67 {
		goto v
	}
	if e&-129 == 67 {
		goto w
	}
v:
	if t != e {
		goto e
	}
	if base.I32_trunc_sat_f64_u(I) != o {
		goto e
	}
	goto b
w:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = be
	ai = Fn3787(m, a+48, a+32)
	b = m.M
	if ai != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aD, b, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, j, l, aP int32
	var c, B, aQ, C, n, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, D int32
	var a1, o, E, F, a2, G, a3, p, H, I, a4, J, a5, q, K, L int32
	var a6, N, a7, r, O, P, a8, a9, ba, bb, bc, s, t, u, bd int32
	var h, be, bf, bg, bh, bi, bj, Q, R, bk, bl, bm, bn, S, bo, T int64
	var U, bp, bq, br, v, bs, bt, V, bu, W, X, bv, bw, bx, w, by int64
	var bz, bA, bB, Y, bC, bD, Z, aa, i, ab, ac, ad, ae, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, af, ag, ah, ai, x, aj, ak, al, am, y, an int64
	var ao, ap, aq, z, ar, as, at, au, A, av, aw, bM, bN, bO, bP, ax int64
	var ay, az, aA, k, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5 int64
	var b6, b7, d, b8, b9, e, f, g, ca, cb, aB, aC, cc float64
	aD = m.G0
	b = aD - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+720)) < 131073 {
		goto g
	}
	Fn1427(m, b+720)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	Fn3806(m, b+688, b+448, 197968, 1500488)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	Fn2475(m, b+704, b+432, b+416)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Q = 4686422022790578176
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	Fn1978(m, b+672, b+400, 1417983854)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	Fn3806(m, b+672, b+384, 124520, 1500560)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = 1
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if bo != S {
		goto t
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	v = S
	d = base.F64_add(b6, float64(20000))
u:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	Fn3806(m, b+656, b+336, 124744, 1500632)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = 1
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if bu != V {
		goto v
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	w = V
	e = base.F64_add(b8, float64(20000))
w:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	Fn3806(m, b+576, b+288, 122000, 1500704)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bB
	Y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	f = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Fn3806(m, b+576, b+272, 121056, 1500776)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	Z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	g = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = b + 528
	l = b + 256
	aP = m.G0
	c = aP - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if B == 6 {
		goto x
	}
	if B != 33 {
		goto y
	}
	aQ = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	ca = *(*float64)(unsafe.Add(a, uint32(l)))
	n = C + base.I32_trunc_sat_f64_u(ca)
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if aR == aQ {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aS != 0 {
		goto A
	}
z:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
b:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	Fn1891(m, j, c)
	a = m.M
h:
	m.G0 = c + 48
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ae+-1) {
		goto B
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto i
	}
j:
	Fn3694(m, 42, 86776)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	T = 4671226772094713856
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	Fn1974(m, b+576, b+368, b+352)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	v = br
	d = b7
	goto u
v:
	W = 4671226772094713856
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Fn1974(m, b+576, b+320, b+304)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	w = bx
	e = b9
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = *(*float64)(unsafe.Add(a, uint32(l)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(cb))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(aW)>>4) & 1)
	goto h
y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto h
A:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = *(*int64)(unsafe.Add(a, uint32(C+aT)))
	if i == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
		goto b
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto b
	}
	if i&4398046511104 != 0 {
		Fn3675(m, c+32, i)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
i:
	Fn1511(m, b+640, 4)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	Fn3806(m, b+624, b+224, 376, 1500848)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bL
	Fn1786(m, b+576, b+208, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = v + -1
	if 3 < uint64(af) {
		goto c
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto C
	}
	ag = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ag) {
		goto D
	}
	ah = ag
E:
	x = ah
k:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	aj = w + -1
	if 3 < uint64(aj) {
		goto d
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto F
	}
	ak = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ak) {
		goto G
	}
	al = ak
H:
	y = al
l:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	an = Y + -1
	if 3 < uint64(an) {
		goto e
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto I
	}
	ao = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ao) {
		goto J
	}
	ap = ao
K:
	z = ap
m:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	ar = Z + -1
	if 3 < uint64(ar) {
		goto f
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto L
	}
	as = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(as) {
		goto M
	}
	at = as
N:
	A = at
n:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn2513(m, b+576, b+176, b+160, b+144, 4, b+496)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bP
	ax = 4686003108860395520
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn1978(m, b+576, b+128, -1907177079)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aA
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn2464(m, b+608, b+112, b+96, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	Fn629(m, b+688, b+64, b+48, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc == 0 {
		goto O
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	s = b + 16
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto o
	}
	if t&2147483519 == 67 {
		goto o
	}
	cc = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cc) != 0) != 0 {
		u = s
		goto P
	}
o:
	u = b
P:
	b2 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
Q:
	m.G0 = b + 2768
	return
B:
	if ae == 0 {
		goto j
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	aX = Fn3680(m, b+240)
	a = m.M
	if aX == 0 {
		goto j
	}
	goto i
c:
	x = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
R:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
S:
	x = base.I64_extend_i32_u(F) | -2212217395085312
	goto k
D:
	ah = 9221120237041090560
	goto E
p:
	a0 = 0
	D = Fn3674(m, a0, 4)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	o = D + a1
	ai = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(d, float64(0))
	if uint64(ai) < 4294967296 {
		goto T
	}
	E = 2
U:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	F = D
	goto S
T:
	E = 1
	goto U
d:
	y = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
F:
	if base.F64_ge(e, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
V:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
W:
	y = base.I64_extend_i32_u(I) | -2212217395085312
	goto l
G:
	al = 9221120237041090560
	goto H
q:
	a2 = 0
	G = Fn3674(m, a2, 4)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	p = G + a3
	am = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(e, float64(0))
	if uint64(am) < 4294967296 {
		goto X
	}
	H = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = H
	I = G
	goto W
X:
	H = 1
	goto Y
e:
	z = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
Z:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	L = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aa:
	z = base.I64_extend_i32_u(L) | -2212217395085312
	goto m
J:
	ap = 9221120237041090560
	goto K
r:
	a4 = 0
	J = Fn3674(m, a4, 4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	q = J + a5
	aq = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(f, float64(0))
	if uint64(aq) < 4294967296 {
		goto ab
	}
	K = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	L = J
	goto aa
ab:
	K = 1
	goto ac
f:
	A = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
L:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
ad:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	P = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ae:
	A = base.I64_extend_i32_u(P) | -2212217395085312
	goto n
M:
	at = 9221120237041090560
	goto N
s:
	a6 = 0
	N = Fn3674(m, a6, 4)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	r = N + a7
	au = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(g, float64(0))
	if uint64(au) < 4294967296 {
		goto af
	}
	O = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	P = N
	goto ae
af:
	O = 1
	goto ag
O:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	goto Q
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var az, b, aA, aB, aC, aD, aE, aF, aG, aH, z, l, aI, A, aJ, aK int32
	var aL, aM, aN, B, aO, n, C, D, aP, E, aQ, o, F, G, aR, H int32
	var aS, p, I, J, aT, K, aU, q, L, N, aV, O, aW, r, P, Q int32
	var aX, R, aY, aZ, a0 int32
	var a1, a2, S, a3, s, a4, a5, T, a6, a7, U, a8, a9, ba, bb, bc int64
	var bd, be, bf, V, bg, bh, W, bi, bj, i, X, Y, Z, aa, ab, t int64
	var ac, ad, ae, af, u, ag, ah, ai, aj, v, ak, al, am, an, w, ao int64
	var ap, aq, ar, as, x, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, j int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, at int64
	var bG, c, bH, bI, bJ, h, y, au, k, av, aw, d, e, f, g, ax float64
	var ay float64
	az = m.G0
	b = az - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+512)) < 131073 {
		goto h
	}
	Fn1427(m, b+512)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	Fn3806(m, b+2560, b+320, 159616, 1311632)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bG
	S = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	Fn3806(m, b+2560, b+304, 95392, 1311704)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	c = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	Fn3806(m, b+2560, b+288, 175368, 1311776)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bH
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	Fn3806(m, b+2560, b+272, 175384, 1311848)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bI
	aG = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aG != 7 {
		goto i
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bJ) != 0 {
		goto i
	}
	h = float64(175400)
u:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l5))) = h
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	z = aH + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))))
	y = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto v
	}
	au = float64(0)
	if base.F64_gt(y, au)|base.F64_lt(y, au) == 1 {
		goto j
	}
	k = h
b:
	A = base.I32_wrap_i64(U)
	if A != 33 {
		goto w
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	Fn1896(m, b+448, b+240)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	aJ = Fn3786(m, b+224, 26696, 8)
	a = m.M
	aw = base.F64_convert_i32_s(aJ)
x:
	if base.F64_eq(aw, float64(0)) != 0 {
		goto y
	}
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	Fn3806(m, b+2560, b+208, 159568, 1311920)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	d = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	Fn3806(m, b+2560, b+192, 159760, 1311992)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	e = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	Fn3806(m, b+2560, b+176, 159592, 1312064)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	f = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	Y = s + -1
	if 3 < uint64(Y) {
		goto c
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	Z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Z) {
		goto A
	}
	aa = Z
B:
	t = aa
k:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -536561674354688
	ac = V + -1
	if 3 < uint64(ac) {
		goto d
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	ad = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ad) {
		goto D
	}
	ae = ad
E:
	u = ae
l:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = W + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	ah = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ah) {
		goto G
	}
	ai = ah
H:
	v = ai
m:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	ak = X + -1
	if 3 < uint64(ak) {
		goto f
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	al = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(al) {
		goto J
	}
	am = al
K:
	w = am
n:
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	ao = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto g
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto L
	}
	aq = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aq) {
		goto M
	}
	ar = aq
N:
	x = ar
o:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn2513(m, b+2560, b+160, b+144, b+128, 6, b+368)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
y:
	R = base.I32_wrap_i64(T)
	if R != 33 {
		goto O
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	Fn1896(m, b+352, b+112)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	aY = Fn3786(m, b+96, 26696, 8)
	a = m.M
	ay = base.F64_convert_i32_s(aY)
P:
	if base.F64_eq(ay, float64(0)) != 0 {
		goto Q
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	Fn2507(m, b+2560, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto R
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
S:
	m.G0 = b + 2576
	return
a:
	return
i:
	h = float64(172656)
	goto u
j:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4685267260703506432
	k = float64(175416)
	goto b
v:
	if l&255 == 0 {
		k = h
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	aI = Fn3680(m, b+256)
	a = m.M
	if aI == 0 {
		k = h
		goto b
	}
	goto j
w:
	if A == 6 {
		goto T
	}
	av = float64(0)
U:
	aw = av
	goto x
T:
	av = float64(1)
	goto U
c:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto k
z:
	if base.F64_ge(c, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
V:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
W:
	t = base.I64_extend_i32_u(D) | -2212217395085312
	goto k
A:
	aa = 9221120237041090560
	goto B
p:
	aN = 0
	B = Fn3674(m, aN, 4)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	n = B + aO
	ab = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(c, float64(0))
	if uint64(ab) < 4294967296 {
		goto X
	}
	C = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	D = B
	goto W
X:
	C = 1
	goto Y
d:
	u = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
Z:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
aa:
	u = base.I64_extend_i32_u(G) | -2212217395085312
	goto l
D:
	ae = 9221120237041090560
	goto E
q:
	aP = 0
	E = Fn3674(m, aP, 4)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	o = E + aQ
	af = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(d, float64(0))
	if uint64(af) < 4294967296 {
		goto ab
	}
	F = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	G = E
	goto aa
ab:
	F = 1
	goto ac
e:
	v = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
F:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
ad:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ae:
	v = base.I64_extend_i32_u(J) | -2212217395085312
	goto m
G:
	ai = 9221120237041090560
	goto H
r:
	aR = 0
	H = Fn3674(m, aR, 4)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	p = H + aS
	aj = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(e, float64(0))
	if uint64(aj) < 4294967296 {
		goto af
	}
	I = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	J = H
	goto ae
af:
	I = 1
	goto ag
f:
	w = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ai:
	w = base.I64_extend_i32_u(N) | -2212217395085312
	goto n
J:
	am = 9221120237041090560
	goto K
s:
	aT = 0
	K = Fn3674(m, aT, 4)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	q = K + aU
	an = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(f, float64(0))
	if uint64(an) < 4294967296 {
		goto aj
	}
	L = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	N = K
	goto ai
aj:
	L = 1
	goto ak
g:
	x = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto o
L:
	if base.F64_ge(g, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
al:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
am:
	x = base.I64_extend_i32_u(Q) | -2212217395085312
	goto o
M:
	ar = 9221120237041090560
	goto N
t:
	aV = 0
	O = Fn3674(m, aV, 4)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	r = O + aW
	as = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(g, float64(0))
	if uint64(as) < 4294967296 {
		goto an
	}
	P = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	Q = O
	goto am
an:
	P = 1
	goto ao
O:
	if R == 6 {
		goto ap
	}
	ax = float64(0)
aq:
	ay = ax
	goto P
ap:
	ax = float64(1)
	goto aq
R:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto S
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, q, r, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, s, an, ao, ap, aq, ar, as, at, au, av, t, u, v, aw int32
	var i, j, k int32
	var c, w, x, ax, ay, y, z, az, aA, A, B, aB, aC, aD, aE, C int64
	var aF, aG, aH, aI, aJ, D, aK, aL, aM, aN, aO, aP, aQ, aR, aS, f int64
	var aT, aU, aV, aW, aX, aY, aZ, E, F, a0, a1, a2, a3, a4, a5, G int64
	var a6, a7, a8, a9, ba, bb, bc, bd, H, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, I, d, br, bs, bt, bu, bv, bw, bx, by int64
	var l, J, K, n, L, N, O, P, Q, R, bz, S, T, bA, bB, bC float64
	var bD, bE, o, U, V, g, W, p, X, h, e, bF float64
	Y = m.G0
	b = Y - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+640)) < 131073 {
		goto g
	}
	Fn1427(m, b+640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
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
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(w+-1) {
		goto o
	}
	l = float64(0)
	J = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_gt(J, l)|base.F64_lt(J, l) == 1 {
		goto h
	}
	e = l
	d = 2
b:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw == 0 {
		goto p
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto i
	}
	if j&2147483519 == 67 {
		goto i
	}
	bF = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bF) != 0) != 0 {
		k = i
		goto q
	}
i:
	k = b
q:
	bv = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
r:
	m.G0 = b + 2688
	return
a:
	return
h:
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(y+-1) {
		goto s
	}
	n = float64(0)
	L = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_gt(L, n)|base.F64_lt(L, n) == 1 {
		goto j
	}
	e = n
	d = 2
	goto b
o:
	x = 2
	K = float64(0)
	if w == 0 {
		e = K
		d = x
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	ab = Fn3680(m, b+448)
	a = m.M
	if ab == 0 {
		e = K
		d = x
		goto b
	}
	goto h
j:
	O = *(*float64)(unsafe.Add(a, uint32(l5)))
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	P = *(*float64)(unsafe.Add(a, uint32(l6)))
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if B != 1 {
		goto t
	}
	if A != 1 {
		goto c
	}
	if base.F64_ne(O, P) != 0 {
		goto c
	}
k:
	e = float64(1)
	d = 2
	goto b
s:
	z = 2
	N = float64(0)
	if y == 0 {
		e = N
		d = z
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	ac = Fn3680(m, b+432)
	a = m.M
	if ac == 0 {
		e = N
		d = z
		goto b
	}
	goto j
c:
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(C+-1) {
		goto u
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l5)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto l
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(D+-1) {
		goto v
	}
	S = *(*float64)(unsafe.Add(a, uint32(l6)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto m
	}
e:
	E = 4685177375627935744
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	Fn1878(m, b+512, b+224, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto w
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn3806(m, b+512, b+80, 172800, 1295216)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bD
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn2464(m, b+608, b+64, b+48, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+608))
	e = bE
	d = bb
	goto b
t:
	q = base.I32_wrap_i64(A)
	r = base.I32_wrap_i64(B)
	if r&-129 != 67 {
		goto x
	}
	if q&-129 == 67 {
		goto y
	}
x:
	if r != q {
		goto c
	}
	if base.I32_trunc_sat_f64_u(O) == base.I32_trunc_sat_f64_u(P) {
		goto k
	}
	goto c
y:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	ad = Fn3787(m, b+416, b+400)
	a = m.M
	if ad != 0 {
		goto k
	}
	goto c
l:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn3806(m, b+512, b+368, 96928, 1295000)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aJ != 1 {
		goto d
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bz, float64(3)) != 0 {
		goto d
	}
	e = float64(0)
	d = 2
	goto b
u:
	if C == 0 {
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	ae = Fn3680(m, b+384)
	a = m.M
	if ae == 0 {
		goto d
	}
	goto l
m:
	aM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	Fn3806(m, b+512, b+336, 96928, 1295072)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aO != 1 {
		goto e
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bA, float64(3)) != 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	Fn3806(m, b+592, b+320, 149176, 1295144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[30]))
	al = Fn3674(m, aj, 6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	s = al + am
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 406
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	Fn735(m, b+512, b+304, l2, b+288, b+272, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+512))
	e = bB
	d = aZ
	goto b
v:
	if D == 0 {
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	ag = Fn3680(m, b+352)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto m
w:
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn3806(m, b+592, b+192, 172816, 1295288)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(H+-1) {
		goto z
	}
	o = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(U, o)|base.F64_lt(U, o) == 1 {
		goto n
	}
	h = o
f:
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	e = h
	d = I
	goto b
n:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn3806(m, b+544, b+160, 172816, 1295360)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	Fn2464(m, b+528, b+144, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bo == 1 {
		t = b + 528
		goto A
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	Fn1523(m, b+512, b+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = b + 512
A:
	g = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
C:
	h = base.F64_convert_i32_u(int32(uint32(v)>>4) & 1)
	goto f
z:
	V = float64(0)
	if H == 0 {
		h = V
		goto f
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	as = Fn3680(m, b+176)
	a = m.M
	if as == 0 {
		h = V
		goto f
	}
	goto n
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		u = 0
		goto D
	}
	W = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), W)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto E
	}
	X = p
F:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
D:
	v = u
	goto C
E:
	X = base.F64_add(p, W)
	goto F
p:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto r
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var k, ad, b, E, o, p, t, u, v, w, F, ae, af, ag, c, q int32
	var l, n, ah, ai, aj, x, y, ak, al, G, H, am, an, I, z, A int32
	var r, J, ao, ap, K, aq, L, ar, N, O, e, f, g, h, i, d int32
	var B, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, P, Q int32
	var C, R, S, aF, D, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var j, T, aO, aP, U, V, W, aQ, aR, X, aS, aT, Y, aU, aV, aW int64
	var aX, aY, s, Z, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, aa int64
	var ba, bb, bc, bd, ab, be, bf, bg, bh, bi, bj, bk, bl, bm, ac int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw float64
	_, _, _, _, _ = al, an, ao, av, ax
	k = 0
	ad = m.G0
	b = ad - 2608
	m.G0 = b
	E = -1
	o = k
	p = k
	t = k
	u = k
	v = k
	w = k
	F = k
h:
	if E == 1 {
		e = o
		f = p
		g = t
		h = u
		i = v
		d = w
		B = F
		goto c
	}
	if 33030144 <= uint32(b+528) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+528)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = w
	Fn1427(m, b+528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	c = ag + l1
	bn = *(*float64)(unsafe.Add(a, uint32(c)+904))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = o
	q = b + 504
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	l = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	n = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	Fn3806(m, b+400, b+264, 85752, 1187936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	bo = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bo
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	bp = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	if U != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	Fn3694(m, 42, 85048)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto k
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
l:
	m.G0 = b + 2608
	return
a:
	aE = int32(m.ExcTag)
	bk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aE == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
c:
	if B != 0 {
		goto o
	}
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bs = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bs
	bt = *(*float64)(unsafe.Add(a, uint32(d)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bt
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	if Y != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	Fn3694(m, 42, 85048)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
i:
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn1559(m, b+384, b+248, 85752, b+232, 1188008, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	bq = *(*float64)(unsafe.Add(a, uint32(c)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	x = c + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = x
	y = c + 1192
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	Fn3806(m, b+352, b+216, 96528, 1188080)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = H
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	br = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = br
	am = *(*int32)(unsafe.Add(a, _consts[21]))
	if G < am {
		L = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	an = 0
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	if I <= z {
		J = z
		goto q
	}
	A = z
r:
	if A != 0 {
		goto s
	}
	r = 8
t:
	if r < I {
		A = r
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = r
	J = r
q:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	K = Fn1423(m, ap, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[22])) = K
	if K != 0 {
		goto u
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	N = ar + L*164 + -164
	O = b + 284
	if O == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	e = y
	f = x
	g = q
	h = l
	i = n
	d = c
	B = 0
	goto c
u:
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	L = aq
	goto e
s:
	r = A << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	bv = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bv
	if aa != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	Fn3694(m, 42, 85048)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
o:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = ay + -1
	a8 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	Fn1559(m, b+432, b+200, 96528, b+184, 1188152, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	bu = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn2507(m, b+320, b+168, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aw + -1
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn1559(m, b+304, b+72, 96528, b+56, 1229264, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	bw = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bw
	if ab != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	Fn3694(m, 42, 85048)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	Fn1559(m, b+288, b+40, 85752, b+24, 1229336, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn3692(m, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
m:
	P = int32(bk)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 284
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if S == 0 {
		goto g
	}
	if R == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == R {
		goto y
	}
	D = 0
z:
	if D != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(b)+2604))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+2600))
		aI = *(*int32)(unsafe.Add(a, uint32(b)+2596))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+2592))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+2588))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+2584))
		E = D
		o = aK
		p = aL
		t = aJ
		u = aI
		v = aH
		w = aG
		F = Q
		goto h
	}
	Fn21(m, C, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	D = S
	goto z
k:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto l
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var R, a, S, T, U, e, c, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av int32
	var f, aw, ax, h, i, ay, az, j, k, aA, aB, l, n, aC, aD, o int64
	var p, aE, aF, q, r, aG, aH, s, t, aI, aJ, u, v, aK, aL, w int64
	var x, aM, aN, y, z, A, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var B, C, aY, aZ, D, a0, a1, a2, E, F, a3, a4, G, H, a5, a6 int64
	var a7, a8, a9, ba, I, J, bb, bc, bd, be, K, L, bf, bg, N, O int64
	var P, Q int64
	var d float64
	_, _ = V, W
	R = m.G0
	a = R - 3008
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto e
	}
	S = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(S-(a+960)) < 131073 {
		goto e
	}
	Fn1427(m, a+960)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = f
	aw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ax
	Fn3806(m, a+944, a+608, 86328, 1159856)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(b, uint32(a)+944))
	h = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if h != 1 {
		goto h
	}
	if base.F64_eq(d, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(d, float64(27)) != 0 {
		goto c
	}
	if base.F64_eq(d, float64(5)) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(16)) != 0 {
		goto d
	}
i:
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = P
	Q = 4684259283418742784
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Fn779(m, l0, l1, a+32)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = a + 3008
	return
a:
	return
j:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
k:
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = N
	O = 4680666079419170816
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	Fn779(m, l0, l1, a+96)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
l:
	bd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = be
	Fn3806(m, a+928, a+176, 86568, 1162880)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = 2
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = K
	L = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	bf = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bg
	Fn780(m, l0, l1, a+160, a+144)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
m:
	a7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a8
	Fn3806(m, a+928, a+272, 86568, 1162736)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ba
	Fn3806(m, a+912, a+256, 86520, 1162808)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = 2
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = I
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = I
	bb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bc
	Fn780(m, l0, l1, a+240, a+224)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
f:
	a3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a4
	Fn3806(m, a+928, a+352, 86568, 1162664)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = 2
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = G
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = G
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a6
	Fn780(m, l0, l1, a+336, a+320)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = E
	F = 4680664979907543040
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	Fn779(m, l0, l1, a+432)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
o:
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aT
	Fn3806(m, a+928, a+560, 146088, 1160000)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aX
	aj = Fn3804(m, a+544, a+528)
	b = m.M
	if aj != 0 {
		goto g
	}
	B = 7
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = B
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = B
	aY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aZ
	ak = Fn3804(m, a+512, a+496)
	b = m.M
	if ak != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 4684260108052463616
	g = a + 736
p:
	D = 195
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = D
	a0 = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a0
	Fn779(m, a+912, l1, a+480)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a2
	goto b
c:
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aP
	Fn3806(m, a+928, a+16, 86568, 1159928)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a))) = aR
	Fn779(m, l0, l1, a)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
d:
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = i
	ay = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = az
	j = 4623507967449235456
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = i
	X = Fn3804(m, a+592, a+576)
	b = m.M
	if X != 0 {
		goto o
	}
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = k
	aA = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aB
	l = 4626041242239631360
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	Y = Fn3804(m, a+464, a+448)
	b = m.M
	if Y != 0 {
		goto n
	}
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = n
	aC = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aD
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	Z = Fn3804(m, a+416, a+400)
	b = m.M
	if Z != 0 {
		goto f
	}
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = p
	aE = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aF
	q = 4624633867356078080
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	aa = Fn3804(m, a+384, a+368)
	b = m.M
	if aa != 0 {
		goto f
	}
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = r
	aG = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aH
	s = 4622382067542392832
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	ab = Fn3804(m, a+304, a+288)
	b = m.M
	if ab != 0 {
		goto m
	}
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = t
	aI = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aJ
	u = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	ac = Fn3804(m, a+208, a+192)
	b = m.M
	if ac != 0 {
		goto l
	}
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = v
	aK = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aL
	w = 4629418941960159232
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = v
	ad = Fn3804(m, a+128, a+112)
	b = m.M
	if ad != 0 {
		goto k
	}
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = x
	aM = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aN
	y = 4629137466983448576
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	ae = Fn3804(m, a+80, a+64)
	b = m.M
	if ae == 0 {
		goto j
	}
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = z
	A = 4680667178930798592
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	Fn779(m, l0, l1, a+48)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
h:
	e = base.I32_trunc_sat_f64_u(d)
	c = base.I32_wrap_i64(h)
	V = base.B2i32(c != 1)
	if c != 1 {
		goto q
	}
	if e == 26 {
		goto c
	}
q:
	if c != 1 {
		goto r
	}
	if e == 27 {
		goto c
	}
r:
	W = base.B2i32(c != 1)
	if c != 1 {
		goto s
	}
	if e == 5 {
		goto c
	}
s:
	if c != 1 {
		goto d
	}
	if e == 16 {
		goto i
	}
	goto d
g:
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = 4680663880395915264
	g = a + 720
	goto p
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, ah, b, u, f, g, v, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, w, d, e, n, x, as, at, au, y, z, av, aw, A, o, p int32
	var h, B, ax, ay, C, az, D, aA, E, F, aB, aC, aD, aE, aF, G int32
	var aG, aH, aI, aJ, aK, H, I, q, J, K, aL, r, aM, aN, aO int32
	var c, L, aP, aQ, N, aR, aS, O, P, Q, aT, aU, R, S, aV, aW int64
	var T, U, aX, aY, aZ, a0, a1, a2, V, W, a3, a4, a5, a6, X, Y int64
	var a7, a8, a9, ba, Z, aa, bb, bc, bd, s, t, i, be, bf, bg, bh int64
	var ab, ac, bi, bj, ad, ae, bk int64
	var bl, bm, bn, bo, j, af, k, ag float64
	_, _, _ = au, aw, ax
	l = 0
	ah = m.G0
	b = ah - 2656
	m.G0 = b
	u = -1
	f = l
	g = l
	v = l
i:
	if u == 1 {
		goto j
	}
	if 33030144 <= uint32(b+576) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+576)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	Fn1427(m, b+576)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == c {
		goto b
	}
	if L != 7 {
		goto k
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	Fn3806(m, b+560, b+280, 156784, 1293848)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if N == 0 {
		goto b
	}
	if N != 7 {
		goto l
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn3806(m, b+480, b+264, 156784, 1293920)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn3806(m, b+544, b+248, 156808, 1293992)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if Q == 0 {
		goto b
	}
	if Q != 7 {
		goto m
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn3806(m, b+464, b+232, 156784, 1294064)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn3806(m, b+528, b+216, 156808, 1294136)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	Fn3806(m, b+416, b+184, 135248, 1294208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn909(m, l0, b+168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = 0
	d = b + 360
	e = b + 2640
o:
	n = w
	x = v
e:
	switch n {
	case 0:
		goto p
	default:
	}
	if x != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn3806(m, b+368, b+152, 172736, 1294352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn3806(m, b+496, b+136, 137992, 1294424)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn3806(m, b+352, b+120, 121080, 1294496)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	if bd&4294967167 == 67 {
		goto r
	}
	j = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = j
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
	G = aE
	i = s
	k = j
t:
	*(*int32)(unsafe.Add(a, _consts[20])) = G + -1
	*(*float64)(unsafe.Add(a, uint32(b)+2632)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	if 1 < uint64(i+-1) {
		goto u
	}
	ag = float64(0)
	if base.F64_gt(k, ag)|base.F64_lt(k, ag) == 1 {
		goto f
	}
c:
	m.G0 = b + 2656
	return
a:
	aK = int32(m.ExcTag)
	bk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
j:
	w = 1
	d = f
	e = g
	goto o
b:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	U = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn1978(m, b+448, b+200, -199021106)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	goto n
p:
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn3806(m, b+400, b+40, 172712, 1294280)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Fn1556(m, b+384, b+24, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto c
	}
	au = 0
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = z
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	if y < av {
		D = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	aw = 0
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	if A <= o {
		B = o
		goto x
	}
	p = o
y:
	if p != 0 {
		goto z
	}
	h = 8
A:
	if h < A {
		p = h
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = h
	B = h
x:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[22]))
	C = Fn1423(m, ay, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[22])) = C
	if C != 0 {
		goto B
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = *(*int32)(unsafe.Add(a, _consts[22]))
	E = aA + D*164 + -164
	F = b + 300
	if F == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	n = 1
	x = 0
	goto e
B:
	az = *(*int32)(unsafe.Add(a, _consts[20]))
	D = az
	goto g
z:
	h = p << 1
	goto A
C:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aF = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	af = *(*float64)(unsafe.Add(a, uint32(b)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	G = aF
	i = t
	k = af
	goto t
r:
	j = float64(1)
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	Fn3806(m, b+320, b+88, 172736, 1294568)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	Fn3806(m, b+304, b+72, 135248, 1294640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn909(m, l0, b+56)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = 0
	goto e
u:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	be = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	aG = Fn3680(m, b+104)
	a = m.M
	if aG == 0 {
		goto c
	}
	goto f
v:
	H = int32(bk)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 300
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if K == 0 {
		goto h
	}
	if J == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if aL == J {
		goto D
	}
	r = 0
E:
	if r != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+2652))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+2648))
		u = r
		f = aM
		g = aN
		v = I
		goto i
	}
	Fn21(m, q, I)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	r = K
	goto E
}
func Fn978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ax, b, ay, az, aA, c, aB, aC, aD, aE, aF, aG, aH, aI, aJ, v int32
	var w, aK, x, y, aL, z, A, aM, aN, aO, aP, aQ, aR, B, C, D int32
	var aS, E, F, G, aT, aU, H, I, aV, J, K, L, aW, e, aX, aY int32
	var d, N, aZ, a0, a1, a2, a3, O, a4, a5, P, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, n, Q, bf, bg, bh, bi, bj, R, bk, bl, S, bm int64
	var bn, T, bo, bp, U, bq, br, bs, bt, bu, bv, V, W, bw, bx, X int64
	var by, bz, bA, Y, bB, bC, Z, bD, bE, bF, aa, bG, bH, bI, bJ, bK int64
	var bL int64
	var bM, ab, ac, bN, bO, bP, ad, ae, af, bQ, f, ag, o, ah, ai, bR float64
	var g, aj, p, ak, al, bS, h, am, q, an, bT, j, ao, r, ap, k float64
	var aq, s, ar, as, bU, i, at, t, au, l, av, u, aw float64
	ax = m.G0
	b = ax - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+624)) < 131073 {
		goto e
	}
	Fn1427(m, b+624)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	c = aA + l1
	bM = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	Fn2469(m, b+544, b+416, b+400, b+384, b+368)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(O+-1) {
		goto g
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto c
	}
	e = l4
b:
	bK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	m.G0 = b + 2672
	return
a:
	return
h:
	Fn3694(m, 42, 85048)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3694(m, 42, 85048)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bN
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	Fn3806(m, b+512, b+336, 91560, 1417112)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aE != 7 {
		goto j
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto k
	}
j:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	Fn976(m, b+512, l1, b+320, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l2))) = be
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	bP = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn2469(m, b+560, b+272, b+256, b+240, b+224)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(R+-1) {
		goto l
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto d
	}
	e = l2
	goto b
g:
	if O == 0 {
		goto c
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	aC = Fn3680(m, b+352)
	a = m.M
	if aC == 0 {
		goto c
	}
	e = l4
	goto b
k:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	af = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = af
	if S == 1 {
		f = af
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	Fn1523(m, b+512, b+192)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = bQ
m:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	if w&106 == 0 {
		goto p
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	ai = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ai
	if T == 1 {
		g = ai
		goto q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	Fn1523(m, b+512, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	g = bR
q:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
s:
	if y&1073741824 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = al
	if U == 1 {
		h = al
		goto t
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	Fn1523(m, b+512, b+160)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	h = bS
t:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
v:
	if A&261930 != 0 {
		goto f
	}
p:
	aM = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 4607182418800017408
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto i
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn1559(m, b+592, b+16, 149152, b, 1417184, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = b + 592
	goto b
d:
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 4607182418800017408
	e = l2
	goto b
l:
	if R == 0 {
		goto d
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	aH = Fn3680(m, b+208)
	a = m.M
	if aH != 0 {
		e = l2
		goto b
	}
	goto d
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		v = 0
		goto w
	}
	ag = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ag)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto x
	}
	ah = o
y:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
w:
	w = v
	goto o
x:
	ah = base.F64_add(o, ag)
	goto y
f:
	Fn977(m, l2, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	bT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bT
	if V == 0 {
		goto h
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	X = 4684332675819896832
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn1777(m, b+576, b+144, b+128, -1595575382)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if by == 1 {
		B = b + 576
		goto z
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	Fn1523(m, b+448, b+112)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	B = b + 448
z:
	j = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
B:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 1 {
		E = l2
		goto C
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	Fn1523(m, b+432, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = b + 432
C:
	k = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(G | D)
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	bF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	Fn1559(m, b+512, b+80, 148216, b+64, 1417256, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	as = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = as
	if aa == 1 {
		i = as
		goto F
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn1523(m, b+512, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+512))
	i = bU
F:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
H:
	if Y == 1 {
		J = l2
		goto I
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	Fn1523(m, b+448, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	J = b + 448
I:
	l = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
K:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = base.F64_convert_i32_s(L | I)
	e = l3
	goto b
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		x = 0
		goto L
	}
	aj = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aj)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto M
	}
	ak = p
N:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
L:
	y = x
	goto s
M:
	ak = base.F64_add(p, aj)
	goto N
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto O
	}
	am = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), am)), h)
	if base.F64_lt(q, float64(0)) != 0 {
		goto P
	}
	an = q
Q:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
O:
	A = z
	goto v
P:
	an = base.F64_add(q, am)
	goto Q
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		C = 0
		goto R
	}
	ao = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ao)), j)
	if base.F64_lt(r, float64(0)) != 0 {
		goto S
	}
	ap = r
T:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
R:
	D = C
	goto B
S:
	ap = base.F64_add(r, ao)
	goto T
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		F = 0
		goto U
	}
	aq = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aq)), k)
	if base.F64_lt(s, float64(0)) != 0 {
		goto V
	}
	ar = s
W:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
U:
	G = F
	goto E
V:
	ar = base.F64_add(s, aq)
	goto W
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		H = 0
		goto X
	}
	at = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), at)), i)
	if base.F64_lt(t, float64(0)) != 0 {
		goto Y
	}
	au = t
Z:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
X:
	I = H
	goto H
Y:
	au = base.F64_add(t, at)
	goto Z
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		K = 0
		goto aa
	}
	av = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), av)), l)
	if base.F64_lt(u, float64(0)) != 0 {
		goto ab
	}
	aw = u
ac:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
aa:
	L = K
	goto K
ab:
	aw = base.F64_add(u, av)
	goto ac
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var k, ad, b, E, o, p, t, u, v, w, F, ae, af, ag, c, q int32
	var l, n, ah, ai, aj, x, y, ak, al, G, H, am, an, I, z, A int32
	var r, J, ao, ap, K, aq, L, ar, N, O, e, f, g, h, i, d int32
	var B, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, P, Q int32
	var C, R, S, aF, D, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var j, T, aO, aP, U, V, W, aQ, aR, X, aS, aT, Y, aU, aV, aW int64
	var aX, aY, s, Z, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, aa int64
	var ba, bb, bc, bd, ab, be, bf, bg, bh, bi, bj, bk, bl, bm, ac int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw float64
	_, _, _, _, _ = al, an, ao, av, ax
	k = 0
	ad = m.G0
	b = ad - 2608
	m.G0 = b
	E = -1
	o = k
	p = k
	t = k
	u = k
	v = k
	w = k
	F = k
h:
	if E == 1 {
		e = o
		f = p
		g = t
		h = u
		i = v
		d = w
		B = F
		goto c
	}
	if 33030144 <= uint32(b+528) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+528)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = w
	Fn1427(m, b+528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	c = ag + l1
	bn = *(*float64)(unsafe.Add(a, uint32(c)+904))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = o
	q = b + 504
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	l = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	n = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	Fn3806(m, b+400, b+264, 85752, 1229408)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	bo = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bo
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	bp = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	if U != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	Fn3694(m, 42, 85048)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto k
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
l:
	m.G0 = b + 2608
	return
a:
	aE = int32(m.ExcTag)
	bk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aE == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
c:
	if B != 0 {
		goto o
	}
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bs = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bs
	bt = *(*float64)(unsafe.Add(a, uint32(d)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bt
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	if Y != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	Fn3694(m, 42, 85048)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
i:
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn1559(m, b+384, b+248, 85752, b+232, 1229480, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	bq = *(*float64)(unsafe.Add(a, uint32(c)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	x = c + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = x
	y = c + 1192
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	Fn3806(m, b+352, b+216, 96528, 1229552)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = H
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	br = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = br
	am = *(*int32)(unsafe.Add(a, _consts[21]))
	if G < am {
		L = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	an = 0
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	if I <= z {
		J = z
		goto q
	}
	A = z
r:
	if A != 0 {
		goto s
	}
	r = 8
t:
	if r < I {
		A = r
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = r
	J = r
q:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	K = Fn1423(m, ap, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[22])) = K
	if K != 0 {
		goto u
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	N = ar + L*164 + -164
	O = b + 284
	if O == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	e = y
	f = x
	g = q
	h = l
	i = n
	d = c
	B = 0
	goto c
u:
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	L = aq
	goto e
s:
	r = A << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	bv = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bv
	if aa != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	Fn3694(m, 42, 85048)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
o:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = ay + -1
	a8 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	Fn1559(m, b+432, b+200, 96528, b+184, 1229624, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	bu = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn2507(m, b+320, b+168, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aw + -1
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn1559(m, b+304, b+72, 96528, b+56, 1229696, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	bw = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bw
	if ab != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	Fn3694(m, 42, 85048)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	Fn1559(m, b+288, b+40, 85752, b+24, 1229768, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = d
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn3692(m, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
m:
	P = int32(bk)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 284
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if S == 0 {
		goto g
	}
	if R == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == R {
		goto y
	}
	D = 0
z:
	if D != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(b)+2604))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+2600))
		aI = *(*int32)(unsafe.Add(a, uint32(b)+2596))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+2592))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+2588))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+2584))
		E = D
		o = aK
		p = aL
		t = aJ
		u = aI
		v = aH
		w = aG
		F = Q
		goto h
	}
	Fn21(m, C, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	D = S
	goto z
k:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto l
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, n, Z, aa, B, ab, ac, ad, o, p, q, ae, af int32
	var f, h, C, ag, ah, ai, i, D, aj, ak, al, r, s, t, am, E int32
	var F, G, u, j, an, ao, ap, g, k, H, aq, v, ar, as, at, au int32
	var d, I, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, w, aP, aQ, aR, aS, aT, aU, aV, J, aW int64
	var aX, aY, aZ, x, a0, a1, a2, a3, a4, l, K, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, e, L, bi, bj, bk, N, bl, O int64
	var bm, bn, P, bo, bp, Q, R, bq, br, c, bs, bt, bu, bv int64
	var bw, y, S, T, bx, z, U, A, V, by, bz, bA float64
	W = m.G0
	b = W - 2864
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+800)) < 131073 {
		goto f
	}
	Fn1427(m, b+800)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if I != 7 {
		goto k
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bw) == 0 {
		goto b
	}
k:
	n = base.I32_wrap_i64(I)
	if n != 33 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	Fn1896(m, b+704, b+512)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	Z = Fn3786(m, b+496, 26712, 6)
	a = m.M
	y = base.F64_convert_i32_s(Z)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = y
	if base.F64_eq(y, float64(0)) != 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	Fn3806(m, b+784, b+480, 47120, 1393496)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if B != 33 {
		goto n
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	Fn1896(m, b+688, b+464)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	ab = Fn3786(m, b+448, 26696, 8)
	a = m.M
	T = base.F64_convert_i32_s(ab)
o:
	if base.F64_eq(T, float64(0)) != 0 {
		goto p
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	Fn1068(m, b+752, l1, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto q
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	o = b + 240
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	bx = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != 0) != 0 {
		q = o
		goto r
	}
g:
	q = b + 224
r:
	aL = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
c:
	m.G0 = b + 2864
	return
a:
	return
b:
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	F = 72
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[26]))))
	u = E * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	if uint32(an) <= uint32(j) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27]))) = j + G
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>4)))) = uint8(F)
	g = j
t:
	k = am + g
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g + 16
	H = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	Fn3768(m, g, H, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(g)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	Fn1657(m, b+2848, b+192, b+176, b+160, b+144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	v = base.I32_wrap_i64(N)
	if v < 6 {
		goto e
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bA) == 0) != 0 {
		goto e
	}
	if v|128 == 195 {
		goto e
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	bm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	P = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Fn1765(m, b+768, b+128, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	R = 4685672155860434944
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn1710(m, b+752, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	Fn1509(m, b+576, b+64, b+48, b+32, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	Fn3692(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = base.F64_convert_i32_u(base.B2i32(2 < uint32(n&-5)) & base.B2i32(n&-129 != 67))
	goto m
n:
	if B == 6 {
		goto v
	}
	S = float64(0)
w:
	T = S
	goto o
v:
	S = float64(1)
	goto w
d:
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	Fn3806(m, b+2848, b+384, 86176, 1394000)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	A = *(*float64)(unsafe.Add(a, uint32(f)+392))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = A
	V = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if x != 1 {
		goto x
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(V, A) != 0 {
		goto b
	}
h:
	by = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = by
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	Fn2464(m, b+720, b+336, b+320, b+304)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto y
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	r = b + 288
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto i
	}
	if s&2147483519 == 67 {
		goto i
	}
	bz = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != 0) != 0 {
		t = r
		goto z
	}
i:
	t = b + 272
z:
	bc = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto c
q:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto c
p:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	Fn3806(m, b+2848, b+432, 86176, 1393928)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	f = af + l1
	z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = z
	U = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if w != 1 {
		goto A
	}
	if h != 1 {
		goto d
	}
	if base.F64_ne(U, z) != 0 {
		goto d
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto B
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto c
A:
	C = base.I32_wrap_i64(w)
	if C&-129 != 67 {
		goto C
	}
	if h&127 == 67 {
		goto D
	}
C:
	if C != h {
		goto d
	}
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(z) {
		goto j
	}
	goto d
D:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	ag = Fn3787(m, b+416, b+400)
	a = m.M
	if ag == 0 {
		goto d
	}
	goto j
B:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto c
x:
	D = base.I32_wrap_i64(x)
	if D&-129 != 67 {
		goto E
	}
	if i&127 == 67 {
		goto F
	}
E:
	if D != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(A) {
		goto h
	}
	goto b
F:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	aj = Fn3787(m, b+368, b+352)
	a = m.M
	if aj == 0 {
		goto b
	}
	goto h
y:
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto c
s:
	ap = Fn3696(m, G, F)
	a = m.M
	g = ap
	goto t
e:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bp
	goto u
}
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, aq, ar, f, r, s, j, g, as, at, au, av, d, aw int32
	var h, t, u, ax, v, ay, w, k, az, aA, x, aB, aC, y, aD, z int32
	var aE, aF, c, A, B, aG, C, D, aH, E, aI, F, aJ, aK, aL, aM int32
	var G, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var H, a2, I, a3, l, n, o, a4 int32
	var e, J, K, a5, a6, a7, a8, a9, L, N, O, ba, bb, P, Q, R int64
	var bc, bd, be, bf, bg, S, T, U, V, W, X, Y, Z, aa, bh, bi int64
	var bj, ab, ac, ad, ae, af, ag, ah, ai, aj, bk, bl, bm, bn, bo, p int64
	var q, i, ak, al, am, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var an int64
	var bA, bB, bC, bD, bE float64
	ao = m.G0
	b = ao - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+704)) < 131073 {
		goto d
	}
	Fn1427(m, b+704)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	ar = 0
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[26]))))
	j = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if uint32(as) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = g + s
	at = *(*int32)(unsafe.Add(a, _consts[29]))
	au = 37
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(g)>>4)))) = uint8(au)
	d = g
h:
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aw+d))) = ar
	h = d + 32
	t = 0
i:
	u = 0
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	v = ax + h
	*(*uint8)(unsafe.Add(a, uint32(v+-16))) = uint8(u)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(v+-24))) = J
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	w = ay + h
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(w+-8))) = J
	k = t + 2
	if 4 != k {
		h = h + 32
		t = k
		goto i
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	x = aA + d + k<<4
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(az)
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aB+d)+4)) = 5
	aC = 0
	y = Fn3674(m, aC, 6)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	z = y + aD
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z))) = f + 1119
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	c = d + aF
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(y)
	Fn3723(m, d)
	a = m.M
	B = Fn3674(m, aE, A)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	C = B + aG
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(C))) = f + 1123
	D = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(B)
	Fn3723(m, d)
	a = m.M
	aH = 0
	E = Fn3674(m, aH, D)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	F = E + aI
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F))) = f + 1122
	aJ = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(E)
	Fn3723(m, d)
	a = m.M
	aK = Fn1861(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aK)
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	Fn3806(m, b+672, b+432, 204632, 1079432)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+680))
	switch G {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 33:
		goto p
	case 67:
		goto e
	default:
	}
	if G == 195 {
		goto e
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673071752606121984
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	aN = Fn3786(m, b+400, 26712, 6)
	a = m.M
	if aN == 0 {
		goto q
	}
	aO = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aO)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	aP = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	Fn3723(m, d)
	a = m.M
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	O = 4686271114819665920
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	Fn1978(m, b+640, b+384, -731454806)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bb
	Fn3806(m, b+624, b+368, 135304, 1466288)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bA
	P = 4686271664575479808
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	Fn2469(m, b+544, b+352, b+336, b+320, b+304)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	S = 4686271114819665920
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	Fn1978(m, b+544, b+288, -731454806)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn3806(m, b+544, b+272, 135304, 1466576)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	bB = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bB
	Y = 4686276612377804800
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	Fn2469(m, b+544, b+256, b+240, b+224, b+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ab = 4686271114819665920
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn1978(m, b+544, b+192, -731454806)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn3806(m, b+544, b+176, 135304, 1467152)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ag
	bC = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bC
	ah = 4686281010424315904
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn2469(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	Fn3806(m, b+544, b+96, 95328, 1467224)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	bD = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bD
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	ak = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn2469(m, b+544, b+80, b+64, b+48, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	H = Fn3674(m, a1, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	I = H + a2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(I))) = f + 1124
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(H)
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 0 {
		goto r
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	l = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto f
	}
	if n&2147483519 == 67 {
		goto f
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bE) != 0) != 0 {
		o = l
		goto s
	}
f:
	o = b
s:
	bu = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
c:
	m.G0 = b + 2752
	return
a:
	return
g:
	av = Fn3696(m, s, 37)
	a = m.M
	d = av
	goto h
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4658498825491578880
	goto b
p:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	Fn1896(m, b+656, b+416)
	a = m.M
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680518744861048832
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673067354559610880
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4647925921678884864
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680517645349421056
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4641803840935428096
	goto b
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto t
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto c
r:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto c
t:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto c
}
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, i, Z, aa, ab, ac, ad, r, s, p, j, ae, af int32
	var ag, ah, g, ai, t, k, u, aj, ak, al, v, l, am, an, ao, ap int32
	var aq, w, x, y, q, n, ar, as, at, h, o, z, au, av int32
	var c, A, aw, ax, ay, az, aA, aB, B, aC, aD, aE, f, aF, aG, aH int64
	var d, C, D, aI, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS, F int64
	var aT, G, aU, aV, H, aW, aX, aY, aZ, I, J, K, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, L, N, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, O, P, Q, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, R int64
	var by, bz, bA, e, S, bB, T, bC, bD, U, V, bE float64
	W = m.G0
	b = W - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+784)) < 131073 {
		goto c
	}
	Fn1427(m, b+784)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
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
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = base.I32_wrap_i64(A)
	if i != 33 {
		goto l
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	Fn1896(m, b+656, b+528)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	Z = Fn3786(m, b+512, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if Z == 0 {
		goto d
	}
e:
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch ad {
	case 0:
		goto m
	default:
	case 7:
		goto n
	}
f:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[26]))))
	p = r * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	if uint32(ae) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27]))) = j + s
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	ag = 72
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(j)>>4)))) = uint8(ag)
	g = j
p:
	ai = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	k = t + g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	u = g + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, t+u, int32(0), int32(32))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aj = 0
	Fn3768(m, g, aj, b+384)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(g+ak))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(g)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	Fn2490(m, b+640, b+368, b+352)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+640))
	F = aS
	T = bB
q:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(l4))) = T
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	l = v + l1
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aT
	bC = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bC
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	bD = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bD
	if G != 6 {
		goto r
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	Fn1927(m, b+608, b+240)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(H+-1) {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+608))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	x = 72
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[26]))))
	q = w * 12
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	if uint32(ar) <= uint32(n) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = n + y
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(n)>>4)))) = uint8(x)
	h = n
u:
	o = v + h
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	Fn3768(m, h, z, b+112)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	Fn3768(m, h, 1, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(h)
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	bn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	Fn1776(m, b+720, b+80, b+64, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
v:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = br
w:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn1339(m, b+640, l1, float64(4), b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
		m.G0 = b + 2832
		return
	}
a:
	return
d:
	aA = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	Fn3806(m, b+640, b+496, 84560, 1412432)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = by
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	Fn3806(m, b+736, b+480, 84576, 1412504)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aE
	if A&4294967295 != 7 {
		goto i
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bz) != 0 {
		goto i
	}
	d = 195
	e = float64(552)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	C = 4685693871215083520
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	Fn2469(m, b+640, b+448, b+432, b+416, b+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if i == 6 {
		goto e
	}
	goto d
i:
	f = 195
	switch i {
	case 0:
		goto x
	case 1:
		d = f
		e = float64(216)
		goto b
	case 2:
		goto y
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 33:
		goto C
	case 67:
		goto j
	default:
	}
	if i == 195 {
		goto j
	}
z:
	d = f
	e = float64(26712)
	goto b
j:
	d = f
	e = float64(2856)
	goto b
C:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	Fn1896(m, b+640, b+464)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d = aH
	e = bA
	goto b
A:
	d = f
	e = float64(84144)
	goto b
B:
	d = f
	e = float64(26696)
	goto b
x:
	d = f
	e = float64(536)
	goto b
y:
	d = f
	e = float64(84128)
	goto b
k:
	F = 7
	T = float64(0)
	goto q
m:
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto k
	}
	goto f
n:
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto f
	}
	goto k
o:
	ah = Fn3696(m, s, 72)
	a = m.M
	g = ah
	goto p
r:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	Fn3806(m, b+672, b+336, 86128, 1690784)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	Fn3633(m, b+640, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bi
	goto w
g:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn3806(m, b+640, b+208, 86128, 1412576)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bE
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	K = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	Fn3633(m, b+720, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto v
s:
	if H == 0 {
		goto h
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	am = Fn3680(m, b+224)
	a = m.M
	if am == 0 {
		goto h
	}
	goto g
t:
	at = Fn3696(m, y, x)
	a = m.M
	h = at
	goto u
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, b, Q, R, f, S, T, g, h, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, i, ae, af, j, k, ag, ah, ai, l, n, aj, ak, al int32
	var am, an, ao, ap, aq, ar int32
	var c, as, at, au, av, o, aw, ax, p, q, ay, az, aA, aB, d, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, r, s, aU, aV, aW, aX, aY, aZ, a0, a1, t, a2, u, v, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, w int64
	var bj, bk, x, y, bl, bm, z, bn, bo, e, A, B, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA int64
	var C, D, E, F, bB, G, H, bC, I, J, K, L, N, O float64
	_, _ = W, X
	P = m.G0
	b = P - 4800
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+688)) < 131073 {
		goto h
	}
	Fn1427(m, b+688)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f == 5 {
		goto g
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	Fn1441(m, b+2752, b+576, b+560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(o+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
i:
	G = *(*float64)(unsafe.Add(a, uint32(l5)))
	r = *(*int64)(unsafe.Add(a, _consts[59]))
	H = *(*float64)(unsafe.Add(a, _consts[60]))
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if s != 1 {
		goto p
	}
	if r != 1 {
		goto c
	}
	if base.F64_ne(G, H) != 0 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
q:
	t = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	if base.I32_wrap_i64(t) != 0 {
		goto r
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bC) == 0 {
		goto e
	}
r:
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	u = *(*int64)(unsafe.Add(a, _consts[59]))
	J = *(*float64)(unsafe.Add(a, _consts[60]))
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if v != 1 {
		goto s
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(I, J) != 0 {
		goto b
	}
k:
	if f != 1 {
		goto t
	}
	a7 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	Fn1759(m, b+2752, b+400, b+384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
u:
	w = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(w+-1) {
		goto v
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+672))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto b
	}
l:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	y = 4680313685942468608
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	Fn2482(m, b+624, b+352, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(z+-1) {
		goto w
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+624))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto b
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	A = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	B = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn3633(m, b+2752, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4800
	return
a:
	return
g:
	E = *(*float64)(unsafe.Add(a, uint32(l5)))
	p = *(*int64)(unsafe.Add(a, _consts[59]))
	F = *(*float64)(unsafe.Add(a, _consts[60]))
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if q != 1 {
		goto x
	}
	if p != 1 {
		goto d
	}
	if base.F64_ne(E, F) != 0 {
		goto d
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	W = 8
	aC = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	X = 0
	aD = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn3633(m, b+2752, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
o:
	if o == 0 {
		goto i
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	T = Fn3680(m, b+544)
	a = m.M
	if T == 0 {
		goto i
	}
	goto g
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn2466(m, b+2752, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f&-129 != 67 {
		goto f
	}
	if 33030144 <= uint32(b+2752) {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+2752)) < 131073 {
		goto n
	}
	Fn1427(m, b+2752)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn1759(m, b+2736, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[67]))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	i = ad + base.I32_trunc_sat_f64_u(bB)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = ae | 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(af)
	goto f
x:
	g = base.I32_wrap_i64(p)
	h = base.I32_wrap_i64(q)
	if h&-129 != 67 {
		goto y
	}
	if g&-129 == 67 {
		goto z
	}
y:
	if h != g {
		goto d
	}
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(F) {
		goto m
	}
	goto d
z:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	U = 0
	aA = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	V = Fn3787(m, b+176, b+160)
	a = m.M
	if V == U {
		goto d
	}
	goto m
c:
	aY = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	Fn2481(m, b+672, b+496, b+480)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
p:
	j = base.I32_wrap_i64(r)
	k = base.I32_wrap_i64(s)
	if k&-129 != 67 {
		goto A
	}
	if j&-129 == 67 {
		goto B
	}
A:
	if k != j {
		goto c
	}
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto j
	}
	goto c
B:
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	ag = 0
	aW = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	ah = Fn3787(m, b+528, b+512)
	a = m.M
	if ah == ag {
		goto c
	}
	goto j
b:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	Fn1432(m, b+2752, b+304, b+288, b+272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
s:
	l = base.I32_wrap_i64(u)
	n = base.I32_wrap_i64(v)
	if n&-129 != 67 {
		goto C
	}
	if l&-129 == 67 {
		goto D
	}
C:
	if n != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(I) == base.I32_trunc_sat_f64_u(J) {
		goto k
	}
	goto b
D:
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	aj = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	ak = Fn3787(m, b+464, b+448)
	a = m.M
	if ak == aj {
		goto b
	}
	goto k
t:
	bd = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn1759(m, b+2752, b+432, b+416)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	goto u
v:
	if w == 0 {
		goto l
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	an = Fn3680(m, b+368)
	a = m.M
	if an != 0 {
		goto b
	}
	goto l
w:
	if z == 0 {
		goto e
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	ap = Fn3680(m, b+320)
	a = m.M
	if ap != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn1469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, b, aN, aO, e, aP, C, aQ, aR, D, aS, E, k, aT, aU, F int32
	var G, aV, H, I, l, aW, aX, aY, aZ, J, n, a0, a1, K, L, a2 int32
	var N, O, o, a3, a4, a5, a6, a7, P, p, a8, a9, Q, R, ba, S int32
	var T, q, bb, bc, U, V, W, r, bd, be, X, Y, bf, Z, aa, s int32
	var bg, bh, bi, bj, ab, t, bk, bl, ac, ad, bm, ae, af, u, bn, bo int32
	var bp, bq, br, bs, bt, ag, bu, bv, v, bw, ah, w, bx, by, ai, aj int32
	var bz, ak, al, x, bA, bB, bC, bD, am, f, d, an, y, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, ao, z, bP, bQ, ap, aq, bR, ar int32
	var as, A, bS, bT int32
	var h, at, bU, bV, bW, bX, bY, bZ, b0, b1, au, b2, b3, av, aw, b4 int64
	var b5, b6, b7, b8, b9, ax, ca, cb, ay, cc, B, az, cd, ce, cf, cg int64
	var aA, g, aB, aC, aD, ch, ci, aE, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aF, aG, cD, cE int64
	var cF, cG, cH, cI, aH int64
	var cJ, cK, aI, aJ, i, aK, cL, aL, cM, j, c, cN, cO, cP float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aU, aW, a1, a3, a9, bb, be, bg, bl, bn, by, bA, bQ, bS
	aM = m.G0
	b = aM - 2544
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+464)) < 131073 {
		goto h
	}
	Fn1427(m, b+464)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(at)
	switch e {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 33:
		goto u
	case 67:
		goto i
	default:
	}
	if e == 195 {
		goto i
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4673071752606121984
c:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	aP = Fn3786(m, b+352, 2856, 6)
	a = m.M
	if aP == 0 {
		goto v
	}
	if e == 195 {
		goto w
	}
	C = 5
x:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = aR + base.I32_trunc_sat_f64_u(cJ)
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
	if k != aT {
		H = E
		I = k
		goto y
	}
	aU = 0
	F = k<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[72])) = F
	G = Fn1423(m, E, F<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = G
	aV = *(*int32)(unsafe.Add(a, _consts[71]))
	H = G
	I = aV
y:
	l = H + I<<4
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = base.F64_convert_i32_u(D + 4)
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = aX + 1
b:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	m.G0 = b + 2544
	return
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658498825491578880
	goto c
u:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	Fn1896(m, b+448, b+368)
	a = m.M
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4680320283012235264
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4680319183500607488
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4647925921678884864
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4680318083988979712
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4641803840935428096
	goto c
v:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	aY = Fn3786(m, b+336, 216, 6)
	a = m.M
	if aY == 0 {
		goto z
	}
	aZ = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	a0 = *(*int32)(unsafe.Add(a, _consts[72]))
	if n != a0 {
		N = J
		O = n
		goto A
	}
	a1 = 0
	K = n<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[72])) = K
	L = Fn1423(m, J, K<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = L
	a2 = *(*int32)(unsafe.Add(a, _consts[71]))
	N = L
	O = a2
A:
	o = N + O<<4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = cK
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = a4 + 1
	goto b
w:
	C = 4
	goto x
z:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	a5 = Fn3786(m, b+320, 81224, 7)
	a = m.M
	if a5 == 0 {
		goto B
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(au+-1) {
		goto C
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto e
	}
	i = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = i
	a7 = 0
	P = *(*int32)(unsafe.Add(a, _consts[70]))
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	a8 = *(*int32)(unsafe.Add(a, _consts[72]))
	if p != a8 {
		S = P
		T = p
		goto D
	}
	a9 = 0
	Q = p<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[72])) = Q
	R = Fn1423(m, P, Q<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = R
	ba = *(*int32)(unsafe.Add(a, _consts[71]))
	S = R
	T = ba
D:
	q = S + T<<4
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = i
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = bc + 1
	goto b
B:
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(aK)
	if at&4294967295 != 0 {
		goto k
	}
	if U != 0 {
		goto k
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[70]))
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	bd = *(*int32)(unsafe.Add(a, _consts[72]))
	if r != bd {
		Z = W
		aa = r
		goto E
	}
	be = 0
	X = r<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[72])) = X
	Y = Fn1423(m, W, X<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = Y
	bf = *(*int32)(unsafe.Add(a, _consts[71]))
	Z = Y
	aa = bf
E:
	s = Z + aa<<4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = float64(0)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = bh + 1
	goto b
e:
	i = float64(0)
	goto j
C:
	if au == 0 {
		goto e
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b3
	a6 = Fn3680(m, b+304)
	a = m.M
	if a6 == 0 {
		goto e
	}
	i = float64(1)
	goto j
k:
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	bi = Fn3804(m, b+288, b+272)
	a = m.M
	if bi == 0 {
		goto F
	}
	bj = 0
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	bk = *(*int32)(unsafe.Add(a, _consts[72]))
	if t != bk {
		ae = ab
		af = t
		goto G
	}
	bl = 0
	ac = t<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[72])) = ac
	ad = Fn1423(m, ab, ac<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = ad
	bm = *(*int32)(unsafe.Add(a, _consts[71]))
	ae = ad
	af = bm
G:
	u = ae + af<<4
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = float64(0)
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = bo + 1
	goto b
F:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[73]))
	br = Fn3786(m, b+256, 26712, 6)
	a = m.M
	if br == bp {
		goto f
	}
	if bq == e {
		goto f
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	Fn1707(m, b+2528, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(cL, float64(0)) != 0 {
		goto H
	}
	if e != 72 {
		goto I
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = base.I32_trunc_sat_f64_u(aK)
	bu = *(*int32)(unsafe.Add(a, uint32(bt+ag)))
	aL = base.F64_convert_i32_u(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aL
	B = ax
	v = ag
	j = aL
J:
	bw = 0
	ah = *(*int32)(unsafe.Add(a, _consts[70]))
	w = *(*int32)(unsafe.Add(a, _consts[71]))
	bx = *(*int32)(unsafe.Add(a, _consts[72]))
	if w != bx {
		ak = ah
		al = w
		goto K
	}
	by = 0
	ai = w<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[72])) = ai
	aj = Fn1423(m, ah, ai<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = aj
	bz = *(*int32)(unsafe.Add(a, _consts[71]))
	ak = aj
	al = bz
K:
	x = ak + al<<4
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(x))) = 12
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = j
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = bB + 1
	c = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = j
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = B
	if B != az {
		goto M
	}
	if base.F64_lt(c, j) != 0 {
		goto l
	}
	goto b
f:
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	Fn3827(m, b)
	a = m.M
	goto b
H:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cC
	aF = 4692296988295692288
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	aG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	Fn1556(m, b+2528, b+224, b+208)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(cO, float64(0)) != 0 {
		goto f
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	Fn3806(m, b+432, b+192, 81952, 1051272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	cP = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ao = *(*int32)(unsafe.Add(a, _consts[70]))
	z = *(*int32)(unsafe.Add(a, _consts[71]))
	bP = *(*int32)(unsafe.Add(a, _consts[72]))
	if z != bP {
		ar = ao
		as = z
		goto N
	}
	bQ = 0
	ap = z<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[72])) = ap
	aq = Fn1423(m, ao, ap<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = aq
	bR = *(*int32)(unsafe.Add(a, _consts[71]))
	ar = aq
	as = bR
N:
	A = ar + as<<4
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(A))) = 16
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = cP
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = bT + 1
	goto b
I:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	Fn2465(m, b+2528, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	cM = *(*float64)(unsafe.Add(a, uint32(b)+448))
	B = ay
	v = U
	j = cM
	goto J
l:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	if e != 72 {
		goto O
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(c)
P:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	d = b + 2528
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	y = an + v
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bE) <= uint32(f) {
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(f) < uint32(bF) {
		goto R
	}
Q:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if base.I32_wrap_i64(aC) != 0 {
		aE = aC
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(v)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	ch = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	Fn2157(m, b+2528, b+32, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	aE = ci
S:
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cN
g:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	Fn1469(m, b+2528, b+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto L
M:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	bC = Fn3800(m, b+160, b+144)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto b
	}
	goto l
O:
	if e&-129 != 67 {
		goto T
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	Fn1679(m, b+2528, b+96, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	goto g
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	am = 0
V:
	f = am
	goto P
U:
	am = -1
	goto V
n:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	Fn2471(m, b+432, b+64, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
R:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = *(*int64)(unsafe.Add(a, uint32(an+bG+f<<3)))
	if g == 0 {
		aB = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
		*(*int64)(unsafe.Add(a, uint32(d))) = aB
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn3675(m, d, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
T:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	Fn2471(m, b+2528, b+128, b+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	goto g
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, am, y, bw, bx, by int64
	var an, z, bz, bA, bB, ao, ap, aq, A, bC, bD, bE, ar, B, bF, bG int64
	var bH, as, at, C, au, D, bI, bJ, bK, av, E, bL, bM, bN, aw, ax int64
	var bO, b, c, F, Q, h, ay, bP, G, H, az, aA, r, R, aB, aC int32
	var S, aD, aE, aF, e, aG, bQ, aH, aI, aJ, s, I, J, T, U, V int32
	var aK, aL, bR, aM, bS, W, aN, aO, bT, aP, f, bU, g, aQ, bV, aR int32
	var aS, i, t, u, bW, aT, bX, aU, X, bY, bZ, aV, aW, j, K, Y int32
	var Z, aa, aX, aY, b0, b1, ab, ac, aZ, b2, a0, a1, a2, b3, b4, a3 int32
	var a4, a5, k, L, ad, ae, af, a6, a7, b5, b6, ag, v, b7, b8, N int32
	var a8, a9, l, O, ah, ai, aj, ba, bb, b9, ca, ak, w int32
	var cb, P, n, d, bc, o, cc, cd, bd, p, q, be, bf, bg, bh, bi float64
	var bj, x, bk, bl, ce float64
	_ = bU
	al = 0
	bO = m.G0
	b = bO - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(cb)
	h = F + Q
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay != -1 {
		e = ay
		goto f
	}
	P = float64(0)
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F+(bP-G)+-4)))
	if H < 0 {
		d = P
		goto b
	}
	if 83 <= c {
		goto q
	}
	r = 1
e:
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < R {
		goto r
	}
	if H < G {
		d = P
		goto b
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(r)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
	S = base.I32_trunc_sat_f64_s(n)
s:
	if S < 0 {
		d = P
		goto b
	}
	aD = S
t:
	d = base.F64_convert_i32_u(aD)
b:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_s(d)
f:
	if e == 0 {
		goto u
	}
	aG = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	if aG < e {
		goto v
	}
	v = aG
	x = base.F64_convert_i32_u(Q)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	bk = base.F64_convert_i32_s(e)
	bl = base.F64_convert_i32_s(v)
	if c != 195 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn2108(m, b+432, b+96, b+80, b+64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
x:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	N = base.I32_trunc_sat_f64_u(bc)
	Fn3779(m, b+496, N, b+48)
	a = m.M
	ce = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a8 = base.I32_trunc_sat_f64_s(ce)
	a9 = 0
	if a9 < a8 {
		goto y
	}
	l = a9
z:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = O + N
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ai) <= uint32(l) {
		ak = O
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(aj) <= uint32(l) {
		ak = O
		goto i
	}
	if uint32(ai) < uint32(aj) {
		goto A
	}
	ba = aj
B:
	bb = (ba - l) << 3
	if bb == 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	base.MemoryFill(m, O+b9+l<<3, int32(0), bb)
C:
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = ca
i:
	*(*int32)(unsafe.Add(a, uint32(ak+N))) = l
	w = N
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	m.G0 = b + 512
	return
q:
	if !(85 <= uint32(c)) {
		r = 2
		goto e
	}
	if !(87 <= uint32(c)) {
		r = 4
		goto e
	}
	if c == 90 {
		goto D
	}
	az = 8
E:
	if c == 89 {
		goto F
	}
	aA = az
G:
	r = aA
	goto e
D:
	az = 4
	goto E
F:
	aA = 2
	goto G
g:
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	aB = 2147483647
I:
	if base.F64_ne(n, n) != 0 {
		goto J
	}
	aC = aB
K:
	S = aC
	goto s
r:
	if R*r+G <= H {
		aD = R
		goto t
	}
	d = P
	goto b
H:
	aB = -2147483648
	goto I
J:
	aC = 0
	goto K
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto L
	}
	aE = 2147483647
M:
	if base.F64_ne(d, d) != 0 {
		goto N
	}
	aF = aE
O:
	e = aF
	goto f
L:
	aE = -2147483648
	goto M
N:
	aF = 0
	goto O
v:
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = F + base.I32_trunc_sat_f64_u(cd)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+4)))
	aP = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = base.I32_trunc_sat_f64_u(bc)
	p = base.F64_convert_i32_u(Q)
	bU = base.B2i32(c != 195)
	g = aP
P:
	aQ = g
Q:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	Fn1603(m, b+496, b+416, b+400, 2, aQ)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto j
	}
	i = base.I32_trunc_sat_f64_s(q)
R:
	if i == -1 {
		v = g
		x = p
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	if e <= t {
		v = g
		x = p
		goto c
	}
	if i != g {
		goto S
	}
	u = t + 1
	if base.B2i32(bT&144 == aP)|base.B2i32(c != 67)|base.B2i32(e <= u) != 0 {
		X = u
		goto T
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(h+u<<1)+4)))
	if uint32((bW+8192)&65535) < 64512 {
		goto U
	}
	aT = t + 2
V:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h+t<<1)+4)))
	if bX&64512 != 55296 {
		goto W
	}
	aU = aT
X:
	X = aU
T:
	if e <= X {
		v = g
		x = p
		goto c
	}
	aQ = X
	goto Q
u:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn1603(m, b+496, b+32, b+16, 2, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aJ = base.I32_trunc_sat_f64_s(o)
Y:
	cc = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = base.I32_trunc_sat_f64_u(cc)
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	T = J + s
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(U) <= uint32(I) {
		W = J
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(V) <= uint32(I) {
		W = J
		goto l
	}
	if uint32(U) < uint32(V) {
		goto Z
	}
	aK = V
aa:
	aL = (aK - I) << 3
	if aL == 0 {
		goto ab
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aM = 0
	base.MemoryFill(m, J+bR+aM, aM, aL)
ab:
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	W = bS
l:
	*(*int32)(unsafe.Add(a, uint32(W+s))) = I
	if aJ != -1 {
		w = s
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn3779(m, b+496, s, b)
	a = m.M
	w = s
	goto d
a:
	return
k:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ac
	}
	aH = 2147483647
ad:
	if base.F64_ne(o, o) != 0 {
		goto ae
	}
	aI = aH
af:
	aJ = aI
	goto Y
ac:
	aH = -2147483648
	goto ad
ae:
	aI = 0
	goto af
Z:
	aK = U
	goto aa
ag:
	v = i
	x = p
	goto c
S:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	be = base.F64_convert_i32_s(t)
	bf = base.F64_convert_i32_s(g)
	if c != 195 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = be
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	Fn2108(m, b+432, b+336, b+320, b+304)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
ai:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn3779(m, b+496, f, b+288)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_le(bd, base.F64_trunc(bg)) != 0 {
		goto aj
	}
	if aO == 0 {
		goto m
	}
	ac = F
	aZ = aO
ak:
	b2 = *(*int32)(unsafe.Add(a, _consts[75]))
	a0 = ac + b2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == -1 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if a2 == -1 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	bh = base.F64_convert_i32_s(a2)
	bi = base.F64_convert_i32_s(a1)
	if c != 195 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	bD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	Fn2108(m, b+432, b+208, b+192, b+176)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
am:
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn3779(m, b+496, f, b+160)
	a = m.M
an:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_le(bd, base.F64_trunc(bj)) != 0 {
		goto ao
	}
	a3 = aZ + -1
	if a3 == 0 {
		goto m
	}
	ac = ac + 8
	aZ = a3
	goto ak
j:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ap
	}
	aR = 2147483647
aq:
	if base.F64_ne(q, q) != 0 {
		goto ar
	}
	aS = aR
as:
	i = aS
	goto R
ap:
	aR = -2147483648
	goto aq
ar:
	aS = 0
	goto as
U:
	aT = u
	goto V
W:
	aU = u
	goto X
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = be
	an = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	Fn2165(m, b+432, b+384, b+368, b+352)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ai
m:
	if i < e {
		g = i
		goto P
	}
	goto ag
aj:
	aV = base.I32_trunc_sat_f64_s(bg)
	aW = 0
	if aW < aV {
		goto at
	}
	j = aW
au:
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = K + f
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(j) {
		ab = K
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(j) {
		ab = K
		goto o
	}
	if uint32(Z) < uint32(aa) {
		goto av
	}
	aX = aa
aw:
	aY = (aX - j) << 3
	if aY == 0 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, K+b0+j<<3, int32(0), aY)
ax:
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = b1
o:
	*(*int32)(unsafe.Add(a, uint32(ab+f))) = j
	w = f
	goto d
at:
	j = aV
	goto au
av:
	aX = Z
	goto aw
ao:
	a4 = base.I32_trunc_sat_f64_s(bj)
	a5 = 0
	if a5 < a4 {
		goto ay
	}
	k = a5
az:
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = L + f
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ae) <= uint32(k) {
		ag = L
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(af) <= uint32(k) {
		ag = L
		goto p
	}
	if uint32(ae) < uint32(af) {
		goto aA
	}
	a6 = af
aB:
	a7 = (a6 - k) << 3
	if a7 == 0 {
		goto aC
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryFill(m, L+b5+k<<3, int32(0), a7)
aC:
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = b6
p:
	*(*int32)(unsafe.Add(a, uint32(ag+f))) = k
	w = f
	goto d
n:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	Fn3779(m, b+496, f, b+272)
	a = m.M
	goto an
al:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	Fn2165(m, b+432, b+256, b+240, b+224)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto am
ay:
	k = a4
	goto az
aA:
	a6 = ae
	goto aB
w:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	av = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	bL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	bM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	Fn2165(m, b+432, b+144, b+128, b+112)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto x
y:
	l = a8
	goto z
A:
	ba = ai
	goto B
}
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[5]))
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
	r = 4677282882140504064
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1887(m, b+384, b+240, b+224)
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
	Fn1773(m, l0, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
h:
	m.G0 = b + 400
	return
d:
	Fn3694(m, 42, 64344)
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
	Fn1779(m, b+288, b+128, b+112)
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
	u = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn1777(m, b+384, b+96, b+80, 378559351)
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
	Fn3694(m, 42, 64272)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3694(m, 42, 64200)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3694(m, 42, 26296)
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
	Fn2469(m, b+384, b+208, b+192, b+176, b+160)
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
	az = Fn3680(m, b+144)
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
	Fn1817(m, b+384, b+64)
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
	Fn1767(m, b+368, b+32)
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
	aI = Fn3680(m, b+48)
	a = m.M
	h = base.F64_convert_i32_u(base.B2i32(aI == 0))
	goto f
}
func Fn1837(m *base.Module) int32 {
	b := m.M
	var at, a, g, au, h, i, j, e, d, av, aw, ax, c, f, k, l int32
	var n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var o int32
	var p, q, r, s, t, aN, u, v, w, x, aO, aP, y, z, A, B int64
	var aQ, aR, C, D, E, F, aS, aT, G, H, I, J, aU, aV, K, L int64
	var N, O, aW, aX, P, Q, R, S, aY, aZ, T, U, V, W, a0, a1 int64
	var X, Y, Z, aa, a2, a3, ab, ac, ad, ae, a4, a5, af, ag, ah, ai int64
	var a6, a7, aj, ak, al, am, a8, a9, an, ao, ap, aq, ba, bb, ar, as int64
	var bc, bd, be, bf int64
	at = m.G0
	a = at - 1136
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[76]))
	if g != 0 {
		o = g
		goto b
	}
	au = *(*int32)(unsafe.Add(b, _consts[5]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[26]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[27])))
	av = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[28])))
	if uint32(av) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[27]))) = d + j
	aw = *(*int32)(unsafe.Add(b, _consts[29]))
	*(*uint8)(unsafe.Add(b, uint32(aw+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = au + c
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
	*(*int32)(unsafe.Add(b, _consts[76])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(c)
	p = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = p
	q = 4680191640151785472
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = q
	Fn1811(m, a+1072, a+656, a+640, a+624, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	u = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = v
	w = 4680195488442482688
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = x
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aP
	Fn1811(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 4677274086047481856
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = z
	A = 4680193289419227136
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = B
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aR
	Fn1811(m, a+1072, a+560, a+544, a+528, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 4677275185559109632
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = D
	E = 4680190540640157696
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aT
	Fn1811(m, a+1072, a+512, a+496, a+480, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = 4677282882140504064
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = H
	I = 4680191090395971584
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = J
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aV
	Fn1811(m, a+1072, a+464, a+448, a+432, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = 4677286180675387392
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = L
	N = 4680192189907599360
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = O
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aX
	Fn1811(m, a+1072, a+416, a+400, a+384, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = 4677294976768409600
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = Q
	R = 4680193839175041024
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = S
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aZ
	Fn1811(m, a+1072, a+368, a+352, a+336, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = 4677301573838176256
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = U
	V = 4680194938686668800
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = W
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a1
	Fn1811(m, a+1072, a+320, a+304, a+288, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = 4677309270419570688
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Y
	Z = 4680192739663413248
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aa
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a3
	Fn1811(m, a+1072, a+272, a+256, a+240, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = 4677323564070731776
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ac
	ad = 4680196038198296576
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a5
	Fn1811(m, a+1072, a+224, a+208, a+192, 10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	af = 4677326862605615104
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ag
	ah = 4680194388930854912
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ai
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a7
	Fn1811(m, a+1072, a+176, a+160, a+144, 10)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aj = 4673038767257288704
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ak
	al = 4680189441128529920
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a9
	Fn1811(m, a+1072, a+128, a+112, a+96, 10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	an = 4673001383861944320
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	ap = 4680189990884343808
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aq
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bb
	Fn1811(m, a+1072, a+80, a+64, a+48, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ar = 4677338957233520640
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = as
	*(*int64)(unsafe.Add(b, uint32(a))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = as
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = be
	bf = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bf
	Fn1811(m, a+1072, a+32, a+16, a, 2)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, _consts[76]))
	o = aM
b:
	m.G0 = a + 1136
	return o
c:
	ax = Fn3696(m, j, i)
	b = m.M
	c = ax
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, u, au, av, v, w, aw, ax, ay, az, aA, aB, aC, aD, x int64
	var y, z, A, B, aE, aF, aG, C, aH, aI, D, E, aJ, aK, aL, aM int64
	var aN, aO, F, G, H, I, aP, aQ, J, aR, aS, K, L, aT, aU, aV int64
	var aW, aX, aY, N, O, aZ, a0, a1, a2, P, a3, a4, a5, a6, a7, a8 int64
	var Q, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, b, bi, R, S, T, o, h, bj, bk, bl, i, p, U, V, W int32
	var X, bm, d, bn, q, Y, bo, Z, bp, aa, ab, ac, r, j, bq, br int32
	var bs, e, k, ad, bt, ae, bu, f, bv, s, af, bw, bx, ag, by, g int32
	var bz, t, ah, bA, bB, ai, bC, aj, bD, bE, bF, c int32
	var bG, ak, al, bH, bI, am, an, bJ, bK, ao, ap, bL, bM, aq, ar, bN float64
	var as, at, bO float64
	l = 0
	bh = m.G0
	b = bh - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if n == l {
		goto h
	}
	if n != 7 {
		goto d
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bG) != 0 {
		goto d
	}
h:
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	S = 7
	T = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[26]))))
	o = R * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if uint32(bj) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = h + T
	bk = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(h)>>4)))) = uint8(S)
	i = h
j:
	p = bi + i
	*(*int64)(unsafe.Add(a, uint32(p))) = 281474976710656
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	U = i + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto k
	}
	W = V
l:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(i)
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(u+-1) {
		goto m
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto e
	}
	c = b + 624
a:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	m.G0 = b + 688
	return
d:
	Z = base.I32_wrap_i64(n)
	if Z&-129 != 67 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	ab = 72
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[26]))))
	r = aa * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	if uint32(bq) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = j + ac
	br = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(j)>>4)))) = uint8(ab)
	e = j
p:
	k = bp + e
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e + 16
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	Fn3768(m, e, ad, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	x = 4679809010105319424
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(e)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn1657(m, b+624, b+208, b+192, b+176, b+160)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(C+-1) {
		goto q
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto f
	}
	c = b + 624
	goto a
i:
	bl = Fn3696(m, T, S)
	a = m.M
	i = bl
	goto j
k:
	W = U
	goto l
e:
	d = b + 624
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bH) == 73760 {
		c = d
		goto a
	}
	v = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1777(m, b+672, b+48, b+32, 132808088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if q&-129 == 67 {
		c = d
		goto a
	}
	if q < 6 {
		c = d
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+672))
	Y = 0
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bI) != Y) == Y {
		c = d
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn1786(m, b+640, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	c = d
	goto a
m:
	X = b + 624
	if u == 0 {
		c = X
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	bm = Fn3680(m, b+64)
	a = m.M
	if bm == 0 {
		c = X
		goto a
	}
	goto e
b:
	return
n:
	switch Z + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Q+-1) {
		goto t
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto c
	}
	c = l3
	goto a
o:
	bs = Fn3696(m, ac, ab)
	a = m.M
	e = bs
	goto p
f:
	f = b + 624
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bJ) == 73760 {
		c = f
		goto a
	}
	D = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn1777(m, b+672, b+128, b+112, 132808088)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if s&-129 == 67 {
		c = f
		goto a
	}
	if s < 6 {
		c = f
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+672))
	af = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bK) != af) == af {
		c = f
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	Fn1786(m, b+640, b+96, b+80)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	c = f
	goto a
q:
	ae = b + 624
	if C == 0 {
		c = ae
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	bu = Fn3680(m, b+144)
	a = m.M
	if bu == 0 {
		c = ae
		goto a
	}
	goto f
s:
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	O = 4679801313523924992
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	Fn1907(m, b+624, b+496, b+480, b+464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(P+-1) {
		goto u
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto g
	}
	c = b + 624
	goto a
r:
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	H = 4679804612058808320
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	Fn1513(m, b+624, b+400, b+384, b+368)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(J+-1) {
		goto v
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		c = b + 624
		goto a
	}
w:
	g = b + 624
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bL) == 73760 {
		c = g
		goto a
	}
	K = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	Fn1777(m, b+672, b+336, b+320, 132808088)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if t&-129 == 67 {
		c = g
		goto a
	}
	if t < 6 {
		c = g
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ah = 0
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bM) != ah) == ah {
		c = g
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	Fn1786(m, b+640, b+304, b+288)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	c = g
	goto a
v:
	ag = b + 624
	if J == 0 {
		c = ag
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	by = Fn3680(m, b+352)
	a = m.M
	if by == 0 {
		c = ag
		goto a
	}
	goto w
g:
	aj = b + 624
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bN) == 73760 {
		c = aj
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	Fn1508(m, b+672, b+432, b+416)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	c = aj
	goto a
u:
	ai = b + 624
	if P == 0 {
		c = ai
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	bC = Fn3680(m, b+448)
	a = m.M
	if bC == 0 {
		c = ai
		goto a
	}
	goto g
c:
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bO) == 73760 {
		c = l3
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	Fn1508(m, b+672, b+256, b+240)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	c = l3
	goto a
t:
	if Q == 0 {
		c = l3
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bE = Fn3680(m, b+272)
	a = m.M
	if bE == 0 {
		c = l3
		goto a
	}
	goto c
	goto c
}
func Fn1921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, B, u, q, ah, ai, aj, ak, al, am, C, D, an, ao, E, F int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, G, aC, aD int64
	var aE, aF, v, aG, f, aH, aI, aJ, aK, H, aL, aM, aN, I, aO, aP int64
	var aQ, J, aR, aS, aT, aU, K, aV, aW, L, aX, aY, aZ, a0 int64
	var a1, b, a2, w, a3, a4, a5, a6, N, O, a7, a8, a9, P, ba, bb int32
	var Q, x, i, R, o, bc, S, T, r, bd, be, bf, U, j, bg, bh int32
	var bi, V, bj, bk, bl, W, bm, X, bn int32
	var bo, p, k, bp, bq, l, y, Y, Z, z, s, t, aa, n, ab, g float64
	var br, ac, ad, bs, A, c, bt, ae, af, ag, e, h float64
	_ = bc
	d = 0
	a1 = m.G0
	b = a1 - 512
	m.G0 = b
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
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 != 0 {
		goto p
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l3))) = B
p:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto i
	}
	if u != 7 {
		goto q
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto i
	}
q:
	w = base.I32_wrap_i64(u)
	if uint32(w+-1) < 2 {
		goto j
	}
	if w == 195 {
		goto j
	}
	if w != 67 {
		goto r
	}
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	Fn1909(m, b+384, b+352, b+336, b+320)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
s:
	C = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	Fn1760(m, b+496, b+304)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	p = float64(-1)
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(k, float64(0)) != 0 {
		h = p
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 != 1 {
		goto t
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = bp
u:
	y = float64(0)
	if base.F64_gt(l, y)|base.F64_lt(l, y) != 1 {
		s = y
		goto k
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		z = l
		goto v
	}
	Y = float64(0)
	Z = base.F64_trunc(l)
	if base.F64_eq(Z, Y) != 0 {
		s = Y
		goto k
	}
	z = Z
v:
	if base.F64_eq(z, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		h = p
		goto d
	}
	s = z
k:
	if base.F64_eq(s, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto w
	}
	t = s
x:
	if base.F64_lt(t, float64(0)) == 0 {
		n = t
		goto l
	}
	aa = base.F64_add(k, t)
	if base.F64_lt(aa, float64(0)) == 0 {
		n = aa
		goto l
	}
	n = float64(0)
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if N == 72 {
		goto y
	}
	if base.F64_lt(n, k) == 0 {
		h = p
		goto d
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = base.I32_wrap_i64(E)
	g = n
z:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn1761(m, b+496, b+272, b+256)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(br, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = g
	if base.B2i32(N|128 == 195) == 0 {
		goto A
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn1679(m, b+400, b+240, b+224)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
B:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+400))
	G = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if G != 1 {
		goto C
	}
	if E != 1 {
		goto e
	}
	if base.F64_ne(ac, ab) != 0 {
		goto e
	}
	e = g
c:
	h = e
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 512
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	bs = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Q = base.I32_trunc_sat_f64_u(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(Q)
	if base.F64_lt(n, k) == 0 {
		h = p
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	i = x + Q
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = base.I32_trunc_sat_f64_u(A)
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = base.I32_wrap_i64(v)
	bc = base.B2i32(o&-129 == 67)
	c = n
D:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	r = base.I32_trunc_sat_f64_s(c)
E:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bd) <= uint32(r) {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(be) <= uint32(r) {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(x+bf+r<<3)))
	if aG == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	j = base.I32_trunc_sat_f64_u(c)
F:
	if 2147483646 < uint32(j) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bg) <= uint32(j) {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bh) <= uint32(j) {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(x+bi+j<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
H:
	af = *(*float64)(unsafe.Add(a, uint32(b)+416))
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if L != 1 {
		goto I
	}
	if v != 1 {
		goto a
	}
	if base.F64_ne(af, A) != 0 {
		goto a
	}
	e = c
	goto c
i:
	Fn3694(m, 42, 4816)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	goto s
b:
	return
t:
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	Fn1514(m, b+496, b+288)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+496))
	l = bq
	goto u
w:
	t = float64(0)
	goto x
e:
	ad = base.F64_add(g, float64(1))
	if base.F64_lt(ad, k) != 0 {
		g = ad
		goto z
	}
	h = p
	goto d
A:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	Fn1759(m, b+496, b+208, b+192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	goto B
C:
	P = base.I32_wrap_i64(G)
	if P&-129 != 67 {
		goto J
	}
	if O&-129 == 67 {
		goto K
	}
J:
	if P != O {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ac) != base.I32_trunc_sat_f64_u(ab) {
		goto e
	}
	e = g
	goto c
K:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	ba = Fn3787(m, b+176, b+160)
	a = m.M
	if ba != 0 {
		e = g
		goto c
	}
	goto e
L:
	h = float64(-1)
	goto d
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	S = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	T = S
P:
	r = T
	goto E
M:
	S = -2147483648
	goto N
O:
	T = 0
	goto P
a:
	ag = base.F64_add(c, float64(1))
	if base.F64_lt(ag, k) != 0 {
		c = ag
		goto D
	}
	goto L
g:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	goto h
f:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn1761(m, b+496, b+80, b+64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(bt, float64(0)) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	Fn1759(m, b+368, b+48, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if J != 1 {
		goto Q
	}
	if v != 1 {
		goto a
	}
	if base.F64_ne(ae, A) != 0 {
		goto a
	}
	e = c
	goto c
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto R
	}
	U = 0
S:
	j = U
	goto F
R:
	U = -1
	goto S
o:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	Fn1759(m, b+416, b+144, b+128)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto H
G:
	if f&4398046511104 != 0 {
		V = b + 496
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
Q:
	W = base.I32_wrap_i64(J)
	if W&-129 != 67 {
		goto T
	}
	if o&-129 == 67 {
		goto U
	}
T:
	if W != o {
		goto a
	}
	if base.I32_trunc_sat_f64_u(ae) != R {
		goto a
	}
	e = c
	goto c
U:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	bm = Fn3787(m, b+16, b)
	a = m.M
	if bm != 0 {
		e = c
		goto c
	}
	goto a
I:
	X = base.I32_wrap_i64(L)
	if X&-129 != 67 {
		goto V
	}
	if o&-129 == 67 {
		goto W
	}
V:
	if X != o {
		goto a
	}
	if base.I32_trunc_sat_f64_u(af) != R {
		goto a
	}
	e = c
	goto c
W:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	bn = Fn3787(m, b+112, b+96)
	a = m.M
	if bn != 0 {
		e = c
		goto c
	}
	goto a
	goto a
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, H, I, aG, aH, J, aI, aJ, K, L, aK, aL, aM, aN, aO, aP int64
	var N, O, aQ, aR, u, P, aS, Q, R, aT, aU, aV, aW, aX, aY, S int64
	var aZ, a0, a1, a2, h, a3, a4, i, T, U, a5, a6, a7, V, j, W int64
	var a8, a9, ba, bb, X, bc, bd, be, bf, p, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, Y, br, bs, Z, aa, bt, bu, bv, bw, bx, by int64
	var bz, b, ab, ac, v, q, bA, bB, bC, bD, k, bE, ad, r, ae, af int32
	var s, w, l, bF, bG, bH, bI, bJ, bK, ag, d, ah, ai, aj, ak, n int32
	var t, bL, al, am, bM, an, ao, bN, bO, bP, ap, bQ, bR, x, bS, bT int32
	var bU, y, bV, bW, aq, bX, bY, bZ, b0, z, ar, b1, b2, as, b3, A int32
	var b4, b5, at, f, au, b6, b7, B, C, D, g, av, b8, b9, aw, ca int32
	var cb, cc, cd, ax, ce, cf, cg, c, ay, E, ch, ci, cj, ck, cl, o int32
	var cm, cn, co, cp, cq, cr, cs, F, az, ct int32
	var G, aA, cu, cv, cw, aB, cx, cy, cz, aC, aD, cA, aE, aF, cB, cC float64
	_, _, _ = b4, cf, ck
	e = 0
	bz = m.G0
	b = bz - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if H == e {
		goto q
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[26]))))
	v = ab * 12
	q = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	if uint32(bA) <= uint32(q) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27]))) = q + ac
	bB = *(*int32)(unsafe.Add(a, _consts[29]))
	bC = 72
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(q)>>4)))) = uint8(bC)
	k = q
s:
	bE = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	r = ad + k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	ae = k + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, ad+ae, int32(0), int32(32))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[26]))))
	w = af * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	if uint32(bF) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))) = l + s
	bG = *(*int32)(unsafe.Add(a, _consts[29]))
	bH = -2
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(l)>>4)))) = uint8(bH)
	if s == 0 {
		ag = l
		goto n
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, bJ+l, bI, s)
	d = l
u:
	if -1 < k {
		aj = k
		goto v
	}
	G = base.F64_convert_i32_u(k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto w
	}
	ah = 2147483647
x:
	if base.F64_ne(G, G) != 0 {
		goto y
	}
	ai = ah
z:
	aj = ai
v:
	ak = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	t = n + d
	I = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 11
	aA = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aA
	if d == ak {
		goto b
	}
	bL = 0
	al = *(*int32)(unsafe.Add(a, _consts[80]))
	if al == bL {
		goto b
	}
	am = int32(uint32(d) >> 4)
	if uint32(d) < uint32(al) {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, _consts[81]))
	an = int32(uint32(d) >> 5)
	ao = bM + an&134217472 + an&224
	aG = *(*int64)(unsafe.Add(a, uint32(ao)))
	aH = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(am))%64))&(aH^-1) == 0 {
		goto B
	}
A:
	bN = *(*int32)(unsafe.Add(a, _consts[82]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
B:
	bP = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bP+am))))
	if ap == 11 {
		goto b
	}
	if ap == 246 {
		goto b
	}
	bQ = 11
	bR = *(*int32)(unsafe.Add(a, _consts[83]))
	x = int32(uint32(d) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+x))))
	switch bS + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
b:
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J == 0 {
		goto d
	}
	if J != 7 {
		goto E
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		goto d
	}
E:
	if H != 6 {
		goto F
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cv) == 73808 {
		goto e
	}
F:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	K = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	Fn1777(m, b+496, b+336, b+320, 132808088)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if z&-129 == 67 {
		goto e
	}
	if z < 6 {
		goto e
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ar = 0
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cw) != ar) == ar {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	Fn1786(m, b+464, b+304, b+288)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
e:
	N = 4676977217907982336
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	Fn1759(m, b+496, b+272, b+256)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(u) != 6 {
		goto G
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	as = 0
	R = P & 4294967295
	if R == 72 {
		B = as
		goto H
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	Fn1507(m, b+432, b+240)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	A = b + 224
	b4 = 0
	b5 = m.G0
	at = 48
	f = b5 - at
	m.G0 = f
	cx = *(*float64)(unsafe.Add(a, uint32(A)))
	aX = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aY
	au = base.I32_trunc_sat_f64_u(cx)
	Fn3771(m, au, 4, f+16)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[20]))
	b7 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(b6 - b7)
	S = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	aZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = aZ
	Fn3771(m, au, 5, f)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, _consts[84])) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, _consts[85])) = a1
	m.G0 = f + at
	cy = *(*float64)(unsafe.Add(a, uint32(b)+432))
	B = base.I32_trunc_sat_f64_u(cy)
H:
	C = n + B
	cz = *(*float64)(unsafe.Add(a, uint32(l0)))
	D = n + base.I32_trunc_sat_f64_u(cz)
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	g = as
o:
	if R != 72 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if av <= g {
		goto g
	}
	if uint32(av) <= uint32(g) {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(b8) <= uint32(g) {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+b9+g<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
i:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	o = g + 1
j:
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	if base.I32_trunc_sat_f64_u(aB) != 79768 {
		goto K
	}
	if a2 != 11 {
		goto L
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn1591(m, b+480, b+112, b+96, b+80)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	g = o
	goto o
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = aA
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Y+-1) {
		goto M
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto k
	}
c:
	m.G0 = b + 512
	return
q:
	Fn3694(m, 42, 49032)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bD = Fn3696(m, ac, 72)
	a = m.M
	k = bD
	goto s
n:
	d = ag
	goto u
t:
	bK = Fn3696(m, s, 0)
	a = m.M
	ag = bK
	goto n
w:
	ah = -2147483648
	goto x
y:
	ai = 0
	goto z
p:
	bZ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
D:
	if d&8191 != 0 {
		goto b
	}
	goto p
C:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[87]))
	y = bU + x*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if bV&8 == bT {
		aq = x
		goto N
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = bW
N:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	bY = base.I32_rem_u_s(d-aq<<13, bX)
	if bY == 0 {
		goto p
	}
	goto b
a:
	return
G:
	Fn3694(m, 42, 49080)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn3694(m, 42, 49120)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	goto i
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if a7 != 0 {
		goto O
	}
	if B == 0 {
		goto d
	}
O:
	cf = 0
	cg = m.G0
	c = cg - 16
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	cA = *(*float64)(unsafe.Add(a, _consts[85]))
	E = ay + base.I32_trunc_sat_f64_u(cA)
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(ch) < 5 {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 4 < uint32(ci) {
		goto Q
	}
P:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(c))) = V
f:
	ck = 0
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[84])) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[85])) = a9
	m.G0 = c + 16
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	Fn1589(m, b+496, b+176)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
I:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	Fn1681(m, b+400, b+208)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(cb) < 3 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(cc) <= 2 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+cd)+16))
	if i == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
m:
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(U+-1) {
		goto S
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		o = g
		goto j
	}
	goto g
J:
	if h&4398046511104 != 0 {
		aw = b + 496
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
l:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	goto m
R:
	if i&4398046511104 != 0 {
		ax = b + 352
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
S:
	if U == 0 {
		o = g
		goto j
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	ce = Fn3680(m, b+192)
	a = m.M
	if ce == 0 {
		o = g
		goto j
	}
	goto g
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ay+cj)+32))
	if j == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
		*(*int64)(unsafe.Add(a, uint32(c))) = W
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn3675(m, c, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
K:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	Fn2464(m, b+496, b+160, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	g = o
	goto o
k:
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cB) == 73808 {
		goto c
	}
	Z = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn1777(m, b+496, b+48, b+32, 132808088)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if F&-129 == 67 {
		goto c
	}
	if F < 6 {
		goto c
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+496))
	az = 0
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != az) == az {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn1786(m, b+464, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
M:
	if Y == 0 {
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	cr = Fn3680(m, b+64)
	a = m.M
	if cr == 0 {
		goto c
	}
	goto k
	goto k
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var O, a, P, Q, R, S, k, l, T, U, g, V, W, X, Y, Z int32
	var aa, h, ab, ac, ad, ae, af, n, i, ag, ah, j, ai, aj, ak, al int32
	var am, d int32
	var c, an, ao, ap, aq, o, p, ar, as, at, au, q, r, av, aw, ax int64
	var ay, s, az, aA, t, u, e, v, w, aB, aC, aD, aE, aF, aG, x int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, y, aS, aT, z, aU int64
	var aV, A, B, aW, aX, C, aY, aZ, D, a0, a1, E, a2, a3, F, a4 int64
	var a5, a6, a7, a8, a9, G, f, H, I, ba, bb, bc, bd, be, bf int64
	var bg, J, K, bh, L, N, bi, bj, bk, bl, bm, bn float64
	O = m.G0
	a = O - 4960
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto f
	}
	P = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(P-(a+848)) < 131073 {
		goto f
	}
	Fn1427(m, a+848)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	an = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aq
	Fn2471(m, a+832, a+512, a+496)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(a)+840))
	if S != 0 {
		goto g
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if base.I32_trunc_sat_f64_u(bg) != 0 {
		goto g
	}
	J = *(*float64)(unsafe.Add(b, uint32(l5)))
	o = *(*int64)(unsafe.Add(b, _consts[88]))
	K = *(*float64)(unsafe.Add(b, _consts[89]))
	p = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if p != 1 {
		goto n
	}
	if o != 1 {
		d = l5
		goto b
	}
	if base.F64_ne(J, K) != 0 {
		d = l5
		goto b
	}
h:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if g < 6 {
		goto c
	}
	bh = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = q
	r = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = r
	av = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	Fn1765(m, a+816, a+128, a+112)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	az = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	t = 4690645521830772736
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	Fn1710(m, a+800, a+96, a+80)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = e
	v = 7
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = e
	w = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	aB = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aC
	Fn1515(m, a+704, a+64, a+48, a+32, a+16)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a))) = aE
	Fn3692(m, a)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	be = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bf
	m.G0 = a + 4960
	return
g:
	aF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aG
	Z = Fn3786(m, a+480, 401760, 7)
	b = m.M
	if Z == 0 {
		goto p
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if 1 < uint64(x+-1) {
		goto q
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+832))
	N = float64(0)
	h = base.F64_gt(L, N) | base.F64_lt(L, N)
i:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_s(h)
r:
	ac = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if ac != 0 {
		goto j
	}
	bi = *(*float64)(unsafe.Add(b, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bi) != 0 {
		goto j
	}
	d = a + 832
	goto b
n:
	k = base.I32_wrap_i64(o)
	l = base.I32_wrap_i64(p)
	if l&-129 != 67 {
		goto s
	}
	if k&-129 == 67 {
		goto t
	}
s:
	if l != k {
		d = l5
		goto b
	}
	if base.I32_trunc_sat_f64_u(J) == base.I32_trunc_sat_f64_u(K) {
		goto h
	}
	d = l5
	goto b
t:
	ar = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = as
	T = 0
	at = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = at
	au = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = au
	U = Fn3787(m, a+160, a+144)
	b = m.M
	if U == T {
		d = l5
		goto b
	}
	goto h
c:
	ax = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ay
	goto o
p:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aK
	Fn2266(m, a+2912, a+448)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aM
	goto r
q:
	if base.B2i32(x == 0) != 0 {
		h = 0
		goto i
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aI
	aa = Fn3680(m, a+464)
	b = m.M
	h = aa
	goto i
j:
	if 33030144 <= uint32(a+2912) {
		goto k
	}
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ad-(a+2912)) < 131073 {
		goto k
	}
	Fn1427(m, a+2912)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
k:
	aN = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aQ
	Fn2268(m, a+2896, a+432, a+416)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = a + 832
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if aR != 1 {
		d = n
		goto b
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	if base.F64_ne(bj, float64(-1)) != 0 {
		d = n
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+840))
	if i < 6 {
		goto d
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bk) == 0) != 0 {
		goto d
	}
	if i|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = y
	aS = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aT
	z = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	Fn1765(m, a+816, a+400, a+384)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
u:
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = A
	B = 4690646071586586624
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = A
	aW = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aX
	Fn1710(m, a+800, a+368, a+352)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+808))
	if j < 6 {
		goto e
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bl) == 0) != 0 {
		goto e
	}
	if j|128 == 195 {
		goto e
	}
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = C
	aY = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aZ
	D = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = C
	Fn1765(m, a+784, a+336, a+320)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
v:
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = E
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a3
	F = 4690646346464493568
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = E
	Fn1710(m, a+768, a+304, a+288)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if a4 != 1 {
		goto l
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if a5 != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	bm = *(*float64)(unsafe.Add(b, uint32(a)+768))
	bn = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_add(bm, bn)
m:
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = G
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = f
	H = 7
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	I = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = H
	ba = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	Fn1515(m, a+576, a+240, a+224, a+208, a+192)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bd
	Fn3692(m, a+176)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aV
	goto u
e:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = a1
	goto v
l:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a9
	Fn1974(m, a+752, a+272, a+256)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn2245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, y, aa, ab, z, A, r, n, ac, ad, ae, af, l, ag, B int32
	var o, C, ah, e, f, ai, aj, ak, al, am, an, ao, D, E, s, p int32
	var ap, aq, ar, as, k, F, at, q, G, g, H, t, au, av, aw, I int32
	var ax, ay, az, aA, aB, J, h, K, u, aC, aD, aE, L, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN int32
	var d, aO, aP, N, O, aQ, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, P, Q, bc, R int64
	var bd, be, bf, bg, bh, S, T, j, bi, v, U, bj, bk, w, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, V, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var c, bM, W, X, bN, bO, bP, Y, bQ, x, bR float64
	_, _ = ai, aj
	Z = m.G0
	b = Z - 4656
	m.G0 = b
	y = 33030144
	if uint32(y) <= uint32(b+512) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+512)) < 131073 {
		goto g
	}
	Fn1427(m, b+512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	z = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[26]))))
	r = z * 12
	n = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	if uint32(ac) <= uint32(n) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = n + A
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(n)>>4)))) = uint8(ae)
	l = n
q:
	ag = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	o = B + l
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	C = l + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	base.MemoryFill(m, B+C, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	ah = 0
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l+e))) = ah
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = base.B2i32(f != 72)
	aj = base.B2i32(f&-129 != 67)
	c = float64(0)
r:
	if f != 72 {
		goto s
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bM))))
	X = base.F64_convert_i32_u(ak)
t:
	if base.F64_lt(c, X) != 0 {
		goto h
	}
u:
	m.G0 = b + 4656
	return
a:
	return
p:
	af = Fn3696(m, A, 72)
	a = m.M
	l = af
	goto q
h:
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	ao = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[26]))))
	s = D * 12
	p = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	if uint32(ap) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27]))) = p + E
	aq = *(*int32)(unsafe.Add(a, _consts[29]))
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(p)>>4)))) = uint8(ar)
	k = p
w:
	F = 0
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	q = at + k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	if f != 72 {
		goto x
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	g = base.I32_trunc_sat_f64_u(c)
y:
	if 2147483646 < uint32(g) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto j
	}
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(bN)
	t = e + H
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(au) <= uint32(g) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(av) <= uint32(g) {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aw+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = i
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	if base.I32_wrap_i64(Q) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(H)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	Fn2157(m, b+448, b+224, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
A:
	be = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
e:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	Fn3806(m, b+2608, b+208, 371144, 1707416)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn3771(m, k, 0, b+192)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = c
	if f != 72 {
		goto B
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	h = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(h) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto l
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = base.I32_trunc_sat_f64_u(bO)
	u = e + K
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aC) <= uint32(h) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aD) <= uint32(h) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aE+h<<3)))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto D
	}
	x = base.F64_reinterpret_i64(j)
	w = 1
m:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = x
f:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	Fn3771(m, k, 1, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(k)
	bR = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+504)))
	if uint32(y) <= uint32(b+2608) {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+2608)) < 131073 {
		goto n
	}
	Fn1427(m, b+2608)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
n:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = V
	if bD != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	aL = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bR))))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(aL)
o:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn2466(m, b+2576, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto r
F:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	am = Fn3800(m, b+352, b+336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		goto u
	}
	goto h
s:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	Fn2465(m, b+2608, b+368)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	N = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = W
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = O
	if N != O {
		goto F
	}
	X = W
	goto t
v:
	as = Fn3696(m, E, 72)
	a = m.M
	k = as
	goto w
c:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = P
	goto d
x:
	if f&-129 != 67 {
		goto G
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	Fn1679(m, b+2608, b+288, b+272)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a5
	goto e
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto H
	}
	G = 0
I:
	g = G
	goto y
H:
	G = -1
	goto I
j:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	Fn2471(m, b+464, b+256, b+240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
z:
	if i&4398046511104 != 0 {
		I = b + 2608
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
G:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	Fn2471(m, b+2608, b+320, b+304)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	goto e
B:
	if f&-129 != 67 {
		goto J
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	Fn1679(m, b+2608, b+144, b+128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	goto f
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto K
	}
	J = 0
L:
	h = J
	goto C
K:
	J = -1
	goto L
l:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	Fn2471(m, b+416, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(K)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	Fn2157(m, b+2608, b+80, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	x = bQ
	w = bk
	goto m
D:
	if j&4398046511104 == 0 {
		goto M
	}
	L = b + 2608
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	Y = bP
	v = bi
N:
	if base.I32_wrap_i64(v) != 0 {
		x = Y
		w = v
		goto m
	}
	goto b
M:
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	v = int64(uint64(j)>>43) & 255
	goto N
J:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	Fn2471(m, b+2608, b+176, b+160)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	goto f
E:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn2465(m, b+2592, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, z, g, h, X, Y, Z, aa, ab, A, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, B, C, p, k, an, ao, ap, i int32
	var l, D, aq, E, e, F, q, ar, as, at, G, au, av, aw, ax, ay int32
	var d, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO int32
	var j, aP, aQ, H, I, aR, aS, aT, aU, aV, aW, aX, aY, r, n, aZ int64
	var a0, a1, a2, J, a3, a4, a5, a6, a7, K, a8, a9, ba, bb, bc, L int64
	var N, bd, be, bf, bg, bh, bi, O, bj, bk, f, bl, s, P, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, o, t, Q, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, u, v int64
	var c, bO, R, S, bP, bQ, bR, bS, bT, bU, bV, T, bW, w, bX, bY float64
	var x, y float64
	_, _ = X, af
	U = m.G0
	b = U - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+512)) < 131073 {
		goto g
	}
	Fn1427(m, b+512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	z = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = base.B2i32(h != 72)
	c = float64(0)
p:
	if h != 72 {
		goto q
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(bO))))
	S = base.F64_convert_i32_u(Y)
r:
	if base.F64_lt(c, S) != 0 {
		goto h
	}
s:
	x = *(*float64)(unsafe.Add(a, uint32(b)+496))
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if u&-129 != 67 {
		y = x
		v = u
		goto i
	}
	d = base.I32_trunc_sat_f64_u(x)
	az = *(*int32)(unsafe.Add(a, _consts[90]))
	if az != d {
		goto t
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = aA
t:
	aB = *(*int32)(unsafe.Add(a, _consts[92]))
	if aB != d {
		goto u
	}
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = aC
u:
	aD = *(*int32)(unsafe.Add(a, _consts[94]))
	if aD != d {
		goto v
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aE
v:
	aF = *(*int32)(unsafe.Add(a, _consts[96]))
	if aF != d {
		goto w
	}
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = aG
w:
	aH = *(*int32)(unsafe.Add(a, _consts[98]))
	if aH != d {
		goto x
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = aI
x:
	aJ = *(*int32)(unsafe.Add(a, _consts[100]))
	if aJ != d {
		goto y
	}
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = aK
y:
	aL = *(*int32)(unsafe.Add(a, _consts[102]))
	if aL != d {
		goto z
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = aM
z:
	aN = *(*int32)(unsafe.Add(a, _consts[104]))
	if aN != d {
		goto A
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = aO
A:
	y = x
	v = u
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2592
	return
a:
	return
B:
	y = float64(0)
	v = 7
	goto i
h:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	if h != 195 {
		goto d
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto d
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = g + base.I32_trunc_sat_f64_u(bP)
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(c, base.F64_convert_i32_s(ac)) == 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ad)
C:
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4638637247447433216
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = n
	af = base.B2i32(r != n)
	if r != n {
		goto D
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_gt(bR, float64(127)) == 0 {
		goto j
	}
E:
	goto B
F:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aa = Fn3800(m, b+384, b+368)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != -1 {
		goto s
	}
	goto h
q:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	Fn2465(m, b+2576, b+400)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	H = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = R
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = I
	if H != I {
		goto F
	}
	S = R
	goto r
d:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	Fn2462(m, b+464, b+352, b+336)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto C
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4634274385308418048
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = J
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if a3 != J {
		goto G
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_ge(bS, float64(65)) != 0 {
		goto k
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = c
	if h != 72 {
		goto H
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	e = base.I32_trunc_sat_f64_u(c)
I:
	if 2147483646 < uint32(e) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto m
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(bU)
	q = g + F
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ar) <= uint32(e) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(as) <= uint32(e) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+at+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto J
	}
	w = base.F64_reinterpret_i64(f)
	o = 1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = w
	t = o
K:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if Q&4294967167 != 67 {
		goto L
	}
	if t&4294967167 != 67 {
		goto f
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn3780(m, b+2576, b+16, b)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
o:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	c = base.F64_add(c, float64(1))
	goto p
D:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	ag = Fn3800(m, b+320, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 1 {
		goto E
	}
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4636033603912859648
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = K
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if a8 != K {
		goto M
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_le(bT, float64(90)) == 0 {
		goto e
	}
N:
	if r != n {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bQ, float64(32))
P:
	B = 72
	C = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[26]))))
	p = z * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	an = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	if uint32(an) <= uint32(k) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27]))) = k + C
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(k)>>4)))) = uint8(B)
	i = k
R:
	l = g + i
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	bh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	Fn3768(m, i, D, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(i)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	bj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	Fn2214(m, b+480, b+176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	t = bk
	goto K
G:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	ai = Fn3800(m, b+288, b+272)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 1 < uint32(ai) {
		goto e
	}
	goto k
M:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	ak = Fn3800(m, b+256, b+240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 0 < ak {
		goto e
	}
	goto N
O:
	L = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	Fn1974(m, b+2576, b+224, b+208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	goto P
Q:
	ap = Fn3696(m, C, B)
	a = m.M
	i = ap
	goto R
c:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	w = bW
	o = bz
	goto n
H:
	if h&-129 != 67 {
		goto S
	}
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn1679(m, b+2576, b+128, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	E = 0
U:
	e = E
	goto I
T:
	E = -1
	goto U
m:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	Fn2471(m, b+2576, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(F)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	bm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	Fn2157(m, b+2576, b+64, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
J:
	if f&4398046511104 == 0 {
		goto V
	}
	G = b + 2576
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	T = bV
	s = bl
W:
	if base.I32_wrap_i64(s) != 0 {
		w = T
		o = s
		goto n
	}
	goto b
V:
	T = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	s = int64(uint64(f)>>43) & 255
	goto W
S:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn2471(m, b+2576, b+160, b+144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
f:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	Fn1593(m, b+2576, b+48, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	goto o
L:
	if Q != 1 {
		goto f
	}
	if t != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bX = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bX, bY)
	goto o
}
func Fn2395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, B, a2, C, h, p, D, E, F, i, G, H, I, J, q, j int32
	var k, K, L, r, N, O, l int32
	var P, a3, a4, a5, a6, a7, Q, a8, a9, ba, bb, bc, R, bd, be, bf int64
	var bg, bh, S, bi, bj, bk, bl, bm, T, bn, bo, bp, bq, br, U, bs int64
	var bt, bu, bv, bw, V, bx, by, bz, bA, bB, W, bC, bD, bE, bF, bG int64
	var X, bH, bI, bJ, bK, bL, Y, bM, bN, bO, bP, bQ, Z, bR, bS, bT int64
	var bU, bV, aa, bW, bX, bY, bZ, b0, ab, b1, b2, b3, b4, b5, ac, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, f, s, e, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, t, u, v, w, ao, ap, x, y, n, z, aq int64
	var A, ar int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, d float64
	var o, as, at, g, au, av, c float64
	aw = m.G0
	b = aw - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ax-(b+464)) < 131073 {
		goto k
	}
	Fn1427(m, b+464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4661507089305174016
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = P
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 != P {
		goto y
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ce, float64(4352)) != 0 {
		goto l
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4676192166605750272
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = R
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd != R {
		goto z
	}
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cg, float64(43360)) != 0 {
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4661612642421440512
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = T
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn != T {
		goto A
	}
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ci, float64(4448)) != 0 {
		goto n
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4677821642838114304
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = V
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx != V {
		goto B
	}
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ck, float64(55216)) != 0 {
		goto o
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4661691807258640384
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = X
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH != X {
		goto C
	}
	cm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cm, float64(4520)) != 0 {
		goto p
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4677825353689858048
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Z
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bR != Z {
		goto D
	}
	co = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(co, float64(55243)) != 0 {
		goto q
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4676284525582483456
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ab
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b1 != ab {
		goto E
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cq, float64(44032)) != 0 {
		goto r
	}
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2528
	return
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4661611542909812736
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Q
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 != Q {
		goto F
	}
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cf, float64(4447)) == 0 {
		goto d
	}
	c = float64(494448)
	goto b
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	az = Fn3800(m, b+448, b+432)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 1 < uint32(az) {
		goto d
	}
	goto l
F:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	aB = Fn3800(m, b+416, b+400)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 1 <= aB {
		goto d
	}
	c = float64(494448)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4676196014896447488
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = S
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi != S {
		goto G
	}
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(ch, float64(43388)) == 0 {
		goto e
	}
	c = float64(494448)
	goto b
z:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	aD = Fn3800(m, b+384, b+368)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 1 < uint32(aD) {
		goto e
	}
	goto m
G:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	aF = Fn3800(m, b+352, b+336)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 1 <= aF {
		goto e
	}
	c = float64(494448)
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4661690707747012608
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = U
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bs != U {
		goto H
	}
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cj, float64(4519)) == 0 {
		goto f
	}
	c = float64(494456)
	goto b
A:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	aH = Fn3800(m, b+320, b+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 1 < uint32(aH) {
		goto f
	}
	goto n
H:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	aJ = Fn3800(m, b+288, b+272)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 1 <= aJ {
		goto f
	}
	c = float64(494456)
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4677824666495090688
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = W
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC != W {
		goto I
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cl, float64(55238)) == 0 {
		goto g
	}
	c = float64(494456)
	goto b
B:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	aL = Fn3800(m, b+256, b+240)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 1 < uint32(aL) {
		goto g
	}
	goto o
I:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	aN = Fn3800(m, b+224, b+208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 1 <= aN {
		goto g
	}
	c = float64(494456)
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4661787464770256896
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Y
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bM != Y {
		goto J
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cn, float64(4607)) == 0 {
		goto h
	}
	c = float64(460160)
	goto b
C:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	aP = Fn3800(m, b+192, b+176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if 1 < uint32(aP) {
		goto h
	}
	goto p
J:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	aR = Fn3800(m, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 1 <= aR {
		goto h
	}
	c = float64(460160)
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4677831950759624704
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aa
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bW != aa {
		goto K
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cp, float64(55291)) == 0 {
		goto i
	}
	c = float64(460160)
	goto b
D:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	aT = Fn3800(m, b+128, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 1 < uint32(aT) {
		goto i
	}
	goto q
K:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	aV = Fn3800(m, b+96, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if 1 <= aV {
		goto i
	}
	c = float64(460160)
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4677819856131719168
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ac
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b6 != ac {
		goto L
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cr, float64(55203)) != 0 {
		goto s
	}
	c = float64(0)
	goto b
E:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	aX = Fn3800(m, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if uint32(aX) <= 1 {
		goto r
	}
	c = float64(0)
	goto b
s:
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 1 {
		B = l1
		goto M
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	Fn1523(m, b+2512, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	B = b + 2512
M:
	cs = *(*float64)(unsafe.Add(a, uint32(B)))
	d = base.F64_add(cs, float64(-44032))
	if base.F64_gt(d, float64(0)) == 0 {
		goto j
	}
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto j
	}
	if base.F64_ne(d, base.F64_trunc(d)) != 0 {
		goto j
	}
	a2 = base.I32_rem_s(base.I32_trunc_sat_f64_s(d), int32(28))
	au = base.F64_convert_i32_s(a2)
N:
	if base.F64_eq(au, float64(0)) != 0 {
		goto O
	}
	av = float64(494472)
P:
	c = av
	goto b
L:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	aZ = Fn3800(m, b+32, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ <= 0 {
		goto s
	}
	c = float64(0)
	goto b
j:
	o = float64(28)
	f = base.I64_reinterpret_f64(o)
	s = f << 1
	if s == 0 {
		goto t
	}
	if base.F64_ne(o, o) != 0 {
		goto t
	}
	e = base.I64_reinterpret_f64(d)
	C = 2047
	h = base.I32_wrap_i64(int64(uint64(e)>>52)) & C
	if h != C {
		goto Q
	}
t:
	as = base.F64_mul(d, o)
	g = base.F64_div(as, as)
c:
	au = g
	goto N
Q:
	ad = e << 1
	if uint64(s) < uint64(ad) {
		goto R
	}
	if ad == s {
		goto S
	}
	at = d
T:
	g = at
	goto c
R:
	p = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if h != 0 {
		goto U
	}
	D = 0
	ae = e << 12
	if ae < 0 {
		i = D
		goto V
	}
	af = ae
	E = D
W:
	F = E + -1
	ag = af << 1
	if -1 < ag {
		af = ag
		E = F
		goto W
	}
	i = F
V:
	ah = e << (uint(base.I64_extend_i32_u(1-i)) % 64)
	if p != 0 {
		aj = ah
		G = i
		goto u
	}
	ak = ah
	H = i
X:
	al = f << 12
	if 0 <= al {
		goto Y
	}
	q = 0
Z:
	t = f << (uint(base.I64_extend_i32_u(1-q)) % 64)
	u = ak
	j = H
	k = q
aa:
	if j <= k {
		x = u
		r = j
		goto v
	}
	v = u
	K = j
ab:
	w = v - t
	if w <= -1 {
		ao = v
		goto w
	}
	if w != 0 {
		ao = w
		goto w
	}
	g = base.F64_mul(d, float64(0))
	goto c
S:
	at = base.F64_mul(d, float64(0))
	goto T
u:
	t = f&4503599627370495 | 4503599627370496
	u = aj
	j = G
	k = p
	goto aa
U:
	ai = e&4503599627370495 | 4503599627370496
	if p == 0 {
		ak = ai
		H = h
		goto X
	}
	aj = ai
	G = h
	goto u
Y:
	am = al
	I = 0
ac:
	J = I + -1
	an = am << 1
	if -1 < an {
		am = an
		I = J
		goto ac
	}
	q = J
	goto Z
v:
	y = x - t
	if y <= -1 {
		n = x
		goto x
	}
	if y != 0 {
		n = y
		goto x
	}
	g = base.F64_mul(d, float64(0))
	goto c
ad:
	x = ap
	r = k
	goto v
w:
	ap = ao << 1
	L = K + -1
	if k < L {
		v = ap
		K = L
		goto ab
	}
	goto ad
x:
	if 4503599627370495 < uint64(n) {
		A = n
		l = r
		goto ae
	}
	z = n
	N = r
af:
	O = N + -1
	aq = z << 1
	if uint64(z) < 2251799813685248 {
		z = aq
		N = O
		goto af
	}
	A = aq
	l = O
ae:
	if l <= 0 {
		goto ag
	}
	ar = A + -4503599627370496 | base.I64_extend_i32_u(l)<<52
ah:
	g = base.F64_reinterpret_i64(ar | e&int64(-9223372036854775807-1))
	goto c
ag:
	ar = int64(uint64(A) >> (uint(base.I64_extend_i32_u(1-l)) % 64))
	goto ah
O:
	av = float64(494464)
	goto P
}
func Fn2483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, j, k, F, G, H, I int32
	var J, K, L, l, n, N, O, P, Q, R, S, T, U, o, p, V int32
	var W, X, g, Y, Z, aa, h, ab, ac, ad, i, ae, af, ag, ah int32
	var f, ai, aj, q, ak, al, am, an, ao, ap, aq, ar, as, at, c, au int64
	var av, aw, ax, ay, az, aA, aB, r, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, d, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, e, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var s, t, bu, u, v, bv, bw float64
	_, _, _ = Z, ac, af
	w = m.G0
	b = w - 2816
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+720)) < 131073 {
		goto e
	}
	Fn1427(m, b+720)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch z + -11 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 19:
		goto l
	case 20:
		goto m
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn3806(m, b+688, b+128, 51232, 1723840)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	S = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if S == 6 {
		goto n
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn2463(m, b+640, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
b:
	m.G0 = b + 2816
	return
a:
	return
g:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto b
c:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn2207(m, b+704, b+160, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
h:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto b
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	Fn2126(m, b+704, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
o:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561850
	ae = *(*int32)(unsafe.Add(a, _consts[106]))
	af = Fn3668(m, ae, 33561868, i)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561850
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
	ac = Fn3668(m, ab, 33561868, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = m.G0
	g = X - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561850
	Y = *(*int32)(unsafe.Add(a, _consts[106]))
	Z = Fn3668(m, Y, 33561868, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	Fn2225(m, l0, b+608, b+592)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	Fn2229(m, l0, b+576, b+560)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aB
	Fn1927(m, b+624, b+544)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(r+-1) {
		goto r
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+624))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto i
	}
	goto d
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn1927(m, b+656, b+336)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(q+-1) {
		goto s
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto c
	}
t:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	Fn3806(m, b+672, b+304, 51232, 1723696)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if C == 6 {
		goto u
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	Fn2463(m, b+640, b+288, b+272, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
v:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	goto g
s:
	if q == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	A = Fn3680(m, b+320)
	a = m.M
	if A == 0 {
		goto c
	}
	goto t
u:
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+672))
	j = base.I32_trunc_sat_f64_u(bu)
	k = *(*int32)(unsafe.Add(a, uint32(E+j)))
	if 2646 <= uint32(k) {
		goto q
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	F = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[107])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(j)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto v
i:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	Fn3806(m, b+672, b+512, 51232, 1723768)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if J == 6 {
		goto w
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	Fn2463(m, b+640, b+496, b+480, b+464)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
x:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	goto h
r:
	if r == 0 {
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	H = Fn3680(m, b+528)
	a = m.M
	if H == 0 {
		goto d
	}
	goto i
w:
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+672))
	l = base.I32_trunc_sat_f64_u(bv)
	n = *(*int32)(unsafe.Add(a, uint32(L+l)))
	if 2646 <= uint32(n) {
		goto p
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	N = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[107])))
	m.T0[N].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(l)|4294967296, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto x
n:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+688))
	o = base.I32_trunc_sat_f64_u(bw)
	p = *(*int32)(unsafe.Add(a, uint32(U+o)))
	if 2646 <= uint32(p) {
		goto o
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	V = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[107])))
	m.T0[V].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(o)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
