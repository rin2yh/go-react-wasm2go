package p229

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p228"
	"unsafe"
)

func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, t, J, K, aA, aB, c, L, e, aC, f int32
	var u, aD, N, O, P, aE, aF, aG, aH, Q, g, aI, h, v, aJ, R int32
	var S, T, aK, aL, U, i, aM, j, w, aN, V, W, X, aO, aP, Y int32
	var k, aQ, l, x, aR, Z, aa, ab, aS, aT, ac, n, aU, o, y, aV int32
	var ad, ae, af, aW, aX, aY, ag, p, aZ, q, z, a0, ah, ai, aj, a1 int32
	var a2, ak, r, a3, s, A, a4, al, am, an, a5, a6, a7, a8, a9 int32
	var d, ba, bb, ao, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var ap, aq, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, B, C int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, D, E, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, F, G, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var ar, as, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, H int64
	var I, at, au, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw float64
	av = m.G0
	b = av - 2656
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aw-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	Fn10157(m, b+560, b+464, 146936, 3472584)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if ao == 0 {
		goto c
	}
	if ao != 7 {
		goto l
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(cj) == 0 {
		goto c
	}
l:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	c = az
m:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	L = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk == 7 {
		goto n
	}
	e = L
o:
	if e == 0 {
		f = L
		goto p
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aC
p:
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(u)>>16) != f {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	N = c + aD
	O = u & 65535
	P = O << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bl
	cl = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cl
q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	Fn9881(m, b+528, b+400, b+384)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if aG == 0 {
		goto r
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	Fn9166(m, b+512, b+368, 46288, b+352, 3472800, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	Q = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw == 7 {
		goto s
	}
	g = Q
t:
	if g == 0 {
		h = Q
		goto u
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aI
u:
	if h == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(v)>>16) != h {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	R = c + aJ
	S = v & 65535
	T = S << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bx
	cn = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cn
v:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	Fn9870(m, b+2640, b+320, b+304, b+288)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bF
	U = 0
	co = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG == 7 {
		goto w
	}
	i = U
x:
	if i == 0 {
		j = U
		goto y
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aM
y:
	if j == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(w)>>16) != j {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	V = c + aN
	W = w & 65535
	X = W << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bH
	cp = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cp
z:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	Fn9870(m, b+2640, b+256, b+240, b+224)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	Y = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bQ == 7 {
		goto A
	}
	k = Y
B:
	if k == 0 {
		l = Y
		goto C
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aQ
C:
	if l == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(x)>>16) != l {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Z = c + aR
	aa = x & 65535
	ab = aa << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bR
	cr = *(*float64)(unsafe.Add(a, uint32(Z+ab+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cr
D:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	Fn9870(m, b+2640, b+192, b+176, b+160)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ac = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto E
	}
	n = ac
F:
	if n == 0 {
		o = ac
		goto G
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aU
G:
	if o == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(y)>>16) != o {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ad = c + aV
	ae = y & 65535
	af = ae << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bZ
	ct = *(*float64)(unsafe.Add(a, uint32(ad+af+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ct
H:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	Fn9881(m, b+2640, b+128, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 4607182418800017408
	ag = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b4 == 7 {
		goto J
	}
	p = ag
K:
	if p == 0 {
		q = ag
		goto L
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aZ
L:
	if q == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[7])))
	if int32(uint32(z)>>16) != q {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ah = c + a0
	ai = z & 65535
	aj = ai << 3
	*(*int64)(unsafe.Add(a, uint32(ah+aj+z&65528)+8)) = 4607182418800017408
	a1 = 2
	*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))) = uint8(a1)
M:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ca
	ak = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 7 {
		goto N
	}
	r = ak
O:
	if r == 0 {
		s = ak
		goto P
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a3
P:
	if s == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[8])))
	if int32(uint32(A)>>16) != s {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	al = c + a4
	am = A & 65535
	an = am << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cc
	cw = *(*float64)(unsafe.Add(a, uint32(al+an+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cw
k:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	at = 4681608910639988736
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		m.G0 = b + 2656
		return
	}
a:
	return
I:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bd
	t = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+K))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aA == t {
		goto Q
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	Fn9166(m, b+496, b+448, 146936, b+432, 3472656, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = J
	goto m
n:
	e = base.I32_trunc_sat_f64_u(ck)
	goto o
d:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	Fn9162(m, b+2640, b+416, 295800, 3472728)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto q
s:
	g = base.I32_trunc_sat_f64_u(cm)
	goto t
e:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	Fn9162(m, b+2640, b+336, 295824, 3472872)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto v
w:
	i = base.I32_trunc_sat_f64_u(co)
	goto x
f:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	Fn9162(m, b+2640, b+272, 280608, 3472944)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
A:
	k = base.I32_trunc_sat_f64_u(cq)
	goto B
g:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	Fn9162(m, b+2640, b+208, 295856, 3473016)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto D
E:
	n = base.I32_trunc_sat_f64_u(cs)
	goto F
h:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	Fn9162(m, b+2640, b+144, 268064, 3473088)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto H
J:
	p = base.I32_trunc_sat_f64_u(cu)
	goto K
i:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn9166(m, b+2640, b+96, 262192, b+80, 3473160, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto M
N:
	r = base.I32_trunc_sat_f64_u(cv)
	goto O
j:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	Fn9162(m, b+2640, b+64, 245008, 3473232)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, h, c, ac, r, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, l, s, e, ap, aq, t, ar, as, at, au, av, aw int32
	var ax, n, u, f, ay, az, v, aA, aB, aC, i, j, w, x, aD, aE int32
	var aF, aG, aH, aI, o, y, g, aJ, aK, z, aL, aM, aN int32
	var d, aO, aP, aQ, aR, aS, A, aT, k, aU, aV, aW, aX, aY, aZ, B int64
	var a0, a1, a2, a3, C, D, a4, a5, a6, a7, E, a8, F, a9, ba, bb int64
	var G, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, H, I, J, bn int64
	var p, bo, bp, bq, K, br, bs, bt, bu, bv, L, bw, bx, by, bz, bA int64
	var bB, bC, bD, N, bE, O, bF, bG, P, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, Q int64
	var R, bQ, bR, S, T, bS, bT, bU, U, V, bV, bW, bX, bY, q, W float64
	var bZ, b0, b1, b2, b3, X, Y, b4 float64
	Z = m.G0
	b = Z - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+848)) < 131073 {
		goto d
	}
	Fn8678(m, b+848)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	R = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	r = h + ac
	bQ = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bQ
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	Fn10157(m, b+800, b+528, 3152, 5579880)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aS
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	Fn10157(m, b+752, b+512, 733520, 5579952)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	Fn9876(m, b+624, b+496, b+480, b+464, b+448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(B+-1) {
		goto h
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+624))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto c
	}
b:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2912
	return
a:
	return
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	Fn10157(m, b+832, b+416, 710344, 5580024)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if ai != 72 {
		goto i
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aj = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bS))+12))
	if aj == 0 {
		goto j
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	Fn10157(m, b+784, b+256, 111680, 5580096)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	Fn10157(m, b+768, b+240, 3152, 5580168)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+24))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	Fn10157(m, b+704, b+224, 721672, 5580240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(F+-1) {
		goto k
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+704))
	V = float64(0)
	l = base.F64_gt(U, V) | base.F64_lt(U, V) ^ 1
e:
	s = 5
	Fn9120(m, b+688, s)
	a = m.M
	bV = *(*float64)(unsafe.Add(a, uint32(b)+688))
	e = h + base.I32_trunc_sat_f64_u(bV)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694469760711131136
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694691106145697792
	ap = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ap)
	bW = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bW
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bb)
	aq = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bT
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if t != 0 {
		goto l
	}
	ar = Fn10115(m, 752568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ar)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	Fn9394(m, b+2896, b+192, 2497344, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	Fn9870(m, b+816, b+160, b+144, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
h:
	if B == 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	ag = Fn10003(m, b+432)
	a = m.M
	if ag != 0 {
		goto b
	}
	goto c
i:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	Fn10157(m, b+688, b+400, 111680, 6302904)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	Fn10157(m, b+2896, b+384, 3152, 6302976)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b2
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	Fn10157(m, b+656, b+368, 721672, 6303048)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(O+-1) {
		goto n
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Y = float64(0)
	o = base.F64_gt(X, Y) | base.F64_lt(X, Y) ^ 1
f:
	y = 5
	Fn9120(m, b+640, y)
	a = m.M
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = h + base.I32_trunc_sat_f64_u(b4)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aG)
	aJ = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aJ)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bD)
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694469760711131136
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = b1
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = b3
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(o)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	if z != 0 {
		goto o
	}
	aL = Fn10115(m, 907832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aL)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	bH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	Fn9394(m, b+2896, b+336, 5580456, b+320)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
p:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	Fn9870(m, b+2896, b+304, b+288, b+272)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
j:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	Fn10157(m, b+2896, b+112, 3152, 5580312)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	bX = *(*float64)(unsafe.Add(a, uint32(c)+24))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	bY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bY
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	Fn10157(m, b+2896, b+96, 721672, 5580384)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = q
	if 1 < uint64(p+-1) {
		goto q
	}
	W = float64(0)
	n = base.F64_gt(q, W) | base.F64_lt(q, W) ^ 1
g:
	u = 5
	Fn9120(m, b+720, u)
	a = m.M
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	f = h + base.I32_trunc_sat_f64_u(bZ)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694469760711131136
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694691106145697792
	ay = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ay)
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = b0
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bq)
	az = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bX
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	if v != 0 {
		goto r
	}
	aA = Fn10115(m, 752624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aA)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	Fn9394(m, b+2896, b+64, 2497416, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
s:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	i = Fn10049(m, aC, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	w = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn10109(m, i, x, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(i)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	Fn9301(m, b+816, b+w, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
k:
	if base.B2i32(F == 0) != 0 {
		l = 1
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	ao = Fn10003(m, b+208)
	a = m.M
	l = base.B2i32(ao == 0)
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto m
q:
	if base.B2i32(p == 0) != 0 {
		n = 1
		goto g
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	ax = Fn10003(m, b+80)
	a = m.M
	n = base.B2i32(ax == 0)
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto s
n:
	if base.B2i32(O == 0) != 0 {
		o = 1
		goto f
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	aI = Fn10003(m, b+352)
	a = m.M
	o = base.B2i32(aI == 0)
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(z)
	goto p
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aG, b, aH, aI, aJ, V, c, p, aK, q, H, aL, W, X, Y, aM int32
	var aN, aO, aP, Z, aa, d, aQ, r, I, aR, ab, ac, ad, ae, aS, aT int32
	var aU, s, J, aV, af, ag, ah, ai, aW, aX, aY, t, K, aZ, aj, ak int32
	var al, am, a0, a1, a2, a3, a4, a5, u, L, a6, an, ao, ap, aq, a7 int32
	var a8, a9, v, N, ba, ar, as, at, au, bb, bc, bd, w, O, be, av int32
	var aw, ax, ay, bf, bg, bh int32
	var az, bi, bj, f, bk, bl, bm, bn, bo, e, bp, bq, x, br, i, bs int64
	var bt, bu, bv, bw, bx, y, j, by, bz, bA, bB, bC, bD, z, k, bE int64
	var bF, bG, bH, bI, bJ, A, l, bK, bL, bM, bN, bO, bP, B, n, bQ int64
	var bR, bS, bT, aA, aB, h, aC, P, bU, bV, bW, bX, bY, bZ int64
	var aD, aE, b0, o, g, Q, b1, C, R, D, S, E, T, F, U, G float64
	var aF float64
	_ = aO
	aG = m.G0
	b = aG - 2512
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+416)) < 131073 {
		goto h
	}
	Fn8678(m, b+416)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(az+-1) {
		goto B
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 838112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(f) == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	V = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bk == 7 {
		goto D
	}
	p = V
E:
	if p == 0 {
		q = V
		goto F
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aK
F:
	if q == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[15])))
	if int32(uint32(H)>>16) != q {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	W = c + aL
	X = H & 65535
	Y = X << 3
	*(*int64)(unsafe.Add(a, uint32(W+Y+H&65528)+8)) = 0
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))) = uint8(aM)
G:
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aO = base.B2i32(e == 0)
	if e == 0 {
		goto b
	}
	if e != 7 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto b
	}
H:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	Fn10157(m, b+2496, b+304, 318152, 5777592)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if x == 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if x != 7 {
		i = x
		C = Q
		goto l
	}
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		i = x
		C = Q
		goto l
	}
b:
	Z = c + l1
	br = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+3568)))
	b1 = *(*float64)(unsafe.Add(a, uint32(Z)+3560))
	i = br
	C = b1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	aa = 0
	if f == 7 {
		goto I
	}
	d = aa
J:
	if d == 0 {
		r = aa
		goto K
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = aQ
K:
	if r == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[16])))
	if int32(uint32(I)>>16) != r {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ab = c + aR
	ac = I & 65535
	ad = 3
	ae = ac << (uint(ad) % 32)
	*(*float64)(unsafe.Add(a, uint32(ab+ae+I&65528)+8)) = C
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ae&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(ad) {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	if e == 0 {
		goto c
	}
	if e != 7 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto c
	}
L:
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	Fn10157(m, b+2496, b+256, 149488, 5777736)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if y == 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if y != 7 {
		j = y
		D = R
		goto o
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		j = y
		D = R
		goto o
	}
c:
	j = 195
	D = float64(726680)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = D
	if d != 0 {
		goto M
	}
	s = 0
N:
	if s == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[17])))
	if int32(uint32(J)>>16) != s {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	af = c + aV
	ag = J & 65535
	ah = 3
	ai = ag << (uint(ah) % 32)
	*(*float64)(unsafe.Add(a, uint32(af+ai+J&65528)+8)) = D
	*(*uint8)(unsafe.Add(a, uint32(af+ag+ai&524224))) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < uint32(ah) {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
O:
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	Fn10157(m, b+2496, b+208, 835520, 5777880)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if z == 0 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if z != 7 {
		k = z
		E = S
		goto r
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		k = z
		E = S
		goto r
	}
d:
	k = 195
	E = float64(123752)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = E
	if d != 0 {
		goto P
	}
	t = 0
Q:
	if t == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[18])))
	if int32(uint32(K)>>16) != t {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aj = c + aZ
	ak = K & 65535
	al = 3
	am = ak << (uint(al) % 32)
	*(*float64)(unsafe.Add(a, uint32(aj+am+K&65528)+8)) = E
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+am&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(al) {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto e
	}
R:
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	Fn10157(m, b+2496, b+160, 149944, 5778024)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if A == 0 {
		goto e
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if A != 7 {
		l = A
		F = T
		goto u
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		l = A
		F = T
		goto u
	}
e:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[19]))
	a4 = Fn10113(m, a3+6830, a2)
	a = m.M
	l = 6
	F = base.F64_convert_i32_u(a4)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = F
	if d != 0 {
		goto S
	}
	u = 0
T:
	if u == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[20])))
	if int32(uint32(L)>>16) != u {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	an = c + a6
	ao = L & 65535
	ap = 3
	aq = ao << (uint(ap) % 32)
	*(*float64)(unsafe.Add(a, uint32(an+aq+L&65528)+8)) = F
	*(*uint8)(unsafe.Add(a, uint32(an+ao+aq&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(ap) {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	if e == 0 {
		goto f
	}
	if e != 7 {
		goto U
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto f
	}
U:
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	Fn10157(m, b+2496, b+112, 835544, 5778168)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if B == 0 {
		goto f
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if B != 7 {
		G = U
		n = B
		goto x
	}
	if base.I32_trunc_sat_f64_u(U) != 0 {
		G = U
		n = B
		goto x
	}
f:
	G = float64(513560)
	n = 195
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = G
	if d != 0 {
		goto V
	}
	v = 0
W:
	if v == 0 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[21])))
	if int32(uint32(N)>>16) != v {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ar = c + ba
	as = N & 65535
	at = 3
	au = as << (uint(at) % 32)
	*(*float64)(unsafe.Add(a, uint32(ar+au+N&65528)+8)) = G
	*(*uint8)(unsafe.Add(a, uint32(ar+as+au&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(at) {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	aA = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9121(m, b+2496, b+64, b+48, b+32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = aF
	if d != 0 {
		goto X
	}
	w = 0
Y:
	if w == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[22])))
	if int32(uint32(O)>>16) != w {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	av = c + be
	aw = O & 65535
	ax = 3
	ay = aw << (uint(ax) % 32)
	*(*float64)(unsafe.Add(a, uint32(av+ay+O&65528)+8)) = aF
	*(*uint8)(unsafe.Add(a, uint32(av+aw+ay&524224))) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < uint32(ax) {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	m.G0 = b + 2512
	return
B:
	if az == 0 {
		goto j
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	aJ = Fn10003(m, b+352)
	a = m.M
	if aJ == 0 {
		goto j
	}
	goto i
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	p = base.I32_trunc_sat_f64_u(b0)
	goto E
k:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	Fn9166(m, b+2496, b+336, 835480, b+320, 5777520, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto G
I:
	d = base.I32_trunc_sat_f64_u(g)
	goto J
m:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	Fn9166(m, b+2496, b+288, 835496, b+272, 5777664, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto n
M:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = aU
	goto N
p:
	by = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	Fn9166(m, b+2496, b+240, 149488, b+224, 5777808, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto q
P:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = aY
	goto Q
s:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	Fn9166(m, b+2496, b+192, 835520, b+176, 5777952, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto t
S:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = a5
	goto T
v:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	Fn9166(m, b+2496, b+144, 149944, b+128, 5778096, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto w
V:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = a9
	goto W
y:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	Fn9166(m, b+2496, b+96, 835544, b+80, 5778240, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto z
X:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = bd
	goto Y
A:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn9166(m, b+2496, b+16, 457640, b, 5778312, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var as, b, at, au, av, aw, v, f, w, ax, h, l, ay, d, x, az int32
	var aA, aB, aC, aD, n, y, z, r, aE, aF, A, aG, B, aH, C, s int32
	var aI, aJ, aK, aL, aM, D, i, o, aN, e, E, aO, aP, aQ, aR, aS int32
	var aT, F, aU, aV, j, aW, p, t, aX, G, H, I, J, aY, aZ, a0 int32
	var K, k, a1, q, u, a2, L, N, O, P, a3, a4, a5, a6, a7, a8 int32
	var a9 int32
	var c, Q, ba, bb, bc, bd, R, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var S, bn, bo, bp, bq, T, br, bs, bt, bu, bv, bw, bx, U, V, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, W, X, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, Y, b0, b1 int64
	var b2, b3, b4, Z, b5, b6, b7, b8, b9, ca, cb, cc, aa, ab, cd, ce int64
	var cf, ac, cg, ch, ci, cj, ck, cl, ad, ae, g, af, cm, cn, co, ag int64
	var cp, cq, cr, cs int64
	var ah, ai, aj, ct, ak, al, cu, am, an, ao, ap, cv, cw, aq, ar, cx float64
	var cy, cz, cA float64
	as = m.G0
	b = as - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(at-(b+864)) < 131073 {
		goto f
	}
	Fn8678(m, b+864)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(Q+-1) {
		goto r
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 897680)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	Fn8752(m, b+848, b+584)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+w))) = v
	aj = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aj
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	Fn9212(m, b+2912, b+568, b+552)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bi
	h = b + 736
	l = b + 536
	ay = m.G0
	d = ay - 48
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x == 6 {
		goto s
	}
	if x != 33 {
		goto t
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bk
	Fn8721(m, d+32, d+16)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bm
	Fn8779(m, h, d)
	a = m.M
i:
	m.G0 = d + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(S+-1) {
		goto u
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+736))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if Q == 0 {
		goto h
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	av = Fn10003(m, b+600)
	a = m.M
	if av == 0 {
		goto h
	}
	goto g
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = *(*float64)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+base.I32_trunc_sat_f64_u(ct))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aB)>>4) & 1)
	goto i
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto i
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aj
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	Fn9894(m, b+832, b+504, b+488, b+472, b+456)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	n = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if n < 6 {
		goto b
	}
	if n&2147483519 == 67 {
		goto b
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+832))
	y = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cu) != y) == y {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = *(*float64)(unsafe.Add(a, uint32(b)+832))
	V = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if V != 1 {
		goto v
	}
	if U != 1 {
		goto c
	}
	if base.F64_ne(an, am) != 0 {
		goto c
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM == 0 {
		goto w
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l2)
	D = f + l2
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[24]))))
	cv = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b0
	i = b + 672
	o = b + 232
	aN = m.G0
	e = aN - 48
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E == 6 {
		goto x
	}
	if E != 33 {
		goto y
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b2
	Fn8721(m, e+32, e+16)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = b4
	Fn8779(m, i, e)
	a = m.M
l:
	m.G0 = e + 48
	Z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(Z+-1) {
		goto z
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if S == 0 {
		goto k
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bo
	aC = Fn10003(m, b+520)
	a = m.M
	if aC == 0 {
		goto k
	}
	goto j
c:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	A = 376
	Fn10157(m, b+816, b+A, A, 6145152)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = n + -6
	if 27 < uint32(B) {
		goto d
	}
	if int32(1)<<(uint(B)%32)&134217731 == 0 {
		goto d
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	Fn8763(m, b+704, b+360)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+704))
	W = *(*int64)(unsafe.Add(a, uint32(b)+824))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+816))
	X = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if X != 1 {
		goto A
	}
	if W != 1 {
		goto b
	}
	if base.F64_eq(ao, ap) != 0 {
		goto d
	}
	goto b
v:
	z = base.I32_wrap_i64(U)
	r = base.I32_wrap_i64(V)
	if r&-129 != 67 {
		goto B
	}
	if z&-129 == 67 {
		goto C
	}
B:
	if r != z {
		goto c
	}
	if r != 4 {
		goto D
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	aE = Fn10146(m, b+440, b+424)
	a = m.M
	if aE != 0 {
		goto c
	}
	goto b
C:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	aF = Fn10130(m, b+408, b+392)
	a = m.M
	if aF != 0 {
		goto b
	}
	goto c
D:
	if base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(am) {
		goto c
	}
	goto b
d:
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	Fn8763(m, b+688, b+280)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	Fn9299(m, b+2912, b+264, b+248)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
A:
	C = base.I32_wrap_i64(W)
	s = base.I32_wrap_i64(X)
	if s&-129 != 67 {
		goto E
	}
	if C&-129 == 67 {
		goto F
	}
E:
	if s != C {
		goto b
	}
	if s != 4 {
		goto G
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	aI = Fn10146(m, b+344, b+328)
	a = m.M
	if aI == 0 {
		goto d
	}
	goto b
F:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	aJ = Fn10130(m, b+312, b+296)
	a = m.M
	if aJ == 0 {
		goto b
	}
	goto d
G:
	if base.I32_trunc_sat_f64_u(ao) == base.I32_trunc_sat_f64_u(ap) {
		goto d
	}
	goto b
H:
	Fn10017(m, 42, 96824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 43, 262008)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(cw))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aQ)>>4) & 1)
	goto l
y:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto l
m:
	Fn9120(m, b+800, 2)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b8
	Fn10157(m, b+784, b+200, 376, 6145224)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	Fn9306(m, b+2912, b+184, b+168)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = -2251799813685248
	aa = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	F = 0
	Fn9895(m, b+768, b+152, b+136, b+120, F, b+664)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aV == 0 {
		goto I
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+848))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if cf == 7 {
		goto J
	}
	j = 0
K:
	if j == 0 {
		p = F
		goto L
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(f+j)+6)))
	p = aW
L:
	if p == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+p<<2&28)+uint32(_consts[26])))
	if int32(uint32(t)>>16) != p {
		goto o
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	aX = *(*int32)(unsafe.Add(a, uint32(f+j)+12))
	G = f + aX
	H = t & 65535
	I = 3
	J = H << (uint(I) % 32)
	cy = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(G+J+t&65528)+8)) = cy
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < uint32(I) {
		goto p
	}
	Fn10056(m, j)
	a = m.M
p:
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cl
	ad = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ae
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn9121(m, b+2912, b+72, b+56, b+40)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cn
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if a0 == 0 {
		goto H
	}
	K = 0
	cz = *(*float64)(unsafe.Add(a, uint32(l0)))
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if co == 7 {
		goto M
	}
	k = K
N:
	if k == 0 {
		q = K
		goto O
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	q = a1
O:
	if q == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+q<<2&28)+uint32(_consts[27])))
	if int32(uint32(u)>>16) != q {
		goto q
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+840))
	a2 = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	L = f + a2
	N = u & 65535
	O = 3
	P = N << (uint(O) % 32)
	cA = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(L+P+u&65528)+8)) = cA
	*(*uint8)(unsafe.Add(a, uint32(L+N+P&524224))) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < uint32(O) {
		goto e
	}
	Fn10056(m, k)
	a = m.M
e:
	m.G0 = b + 2928
	return
z:
	if Z == 0 {
		goto n
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	aR = Fn10003(m, b+216)
	a = m.M
	if aR == 0 {
		goto n
	}
	goto m
J:
	j = base.I32_trunc_sat_f64_u(cx)
	goto K
o:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	Fn9166(m, b+2912, b+104, 693592, b+88, 6145296, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto p
M:
	k = base.I32_trunc_sat_f64_u(cz)
	goto N
q:
	cp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	Fn9166(m, b+2912, b+24, 693616, b+8, 6145368, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, ao, ap, B, c, e, aq, f, s, ar, C, D, E, as, at int32
	var au, av, aw, ax, ay, F, g, az, h, t, aA, G, H, I, aB, aC int32
	var aD, aE, aF, J, i, aG, j, u, aH, K, L, N, aI, O, k, aJ int32
	var l, v, aK, P, Q, R, aL, S, n, aM, o, w, aN, T, U, V int32
	var aO, aP, aQ, aR, aS, x, aT, aU, W, p, aV, q, y, aW, X, Y int32
	var Z, aX, aY, aZ int32
	var d, a0, a1, a2, a3, aa, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, ab, bp, bq, br, ac int64
	var ad, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ae, af, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, ag, bM, bN, bO, ah, ai, bP, bQ, aj int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, z, A, r, b9, ca, cb, cc, ak int64
	var cd, ce, cf, cg, ch, ci, al, am, cj, ck, cl, cm, cn, co, cp, cq float64
	var cr, cs float64
	an = m.G0
	b = an - 2704
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	d = 0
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
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 7 {
		goto l
	}
	e = B
m:
	if e == 0 {
		f = B
		goto n
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aq
n:
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(s)>>16) != f {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + ar
	D = s & 65535
	E = D << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a1
	ce = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = ce
o:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	if base.I32_wrap_i64(aa) != 72 {
		goto p
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+608))
	at = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cf))+12))
	if at == 0 {
		goto q
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	Fn10157(m, b+576, b+368, 212544, 4192728)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	Fn9881(m, b+592, b+352, b+336)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	F = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto r
	}
	g = F
s:
	if g == 0 {
		h = F
		goto t
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = az
t:
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[29])))
	if int32(uint32(t)>>16) != h {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + aA
	H = t & 65535
	I = H << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bm
	ch = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = ch
u:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bp
	if base.I32_wrap_i64(ab) != 72 {
		goto v
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aC = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ci))))
	am = base.F64_convert_i32_u(aC)
w:
	if base.F64_gt(am, float64(0)) != 0 {
		goto f
	}
x:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b4
	W = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto y
	}
	p = W
z:
	if p == 0 {
		q = W
		goto A
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aV
A:
	if q == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(y)>>16) != q {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	X = c + aW
	Y = y & 65535
	Z = Y << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b6
	cs = *(*float64)(unsafe.Add(a, uint32(X+Z+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = cs
B:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	Fn9870(m, b+2688, b+224, b+208, b+192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 0 {
		goto D
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
E:
	m.G0 = b + 2704
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(cd)
	goto m
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	Fn9162(m, b+2688, b+432, 463288, 4192656)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto o
p:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	Fn10157(m, b+560, b+416, 212544, 6236808)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	Fn9881(m, b+2688, b+400, b+384)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
q:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	Fn8734(m, b+2688, b+320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	goto d
r:
	g = base.I32_trunc_sat_f64_u(cg)
	goto s
e:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	Fn9162(m, b+2688, b+304, 463288, 4192800)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto u
f:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	J = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto F
	}
	i = J
G:
	if i == 0 {
		j = J
		goto H
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aG
H:
	if j == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[31])))
	if int32(uint32(u)>>16) != j {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + aH
	L = u & 65535
	N = L << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bz
	ck = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = ck
I:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	O = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto J
	}
	k = O
K:
	if k == 0 {
		l = O
		goto L
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aJ
L:
	if l == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[32])))
	if int32(uint32(v)>>16) != l {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + aK
	Q = v & 65535
	R = Q << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bD
	cm = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = cm
M:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	S = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto N
	}
	n = S
O:
	if n == 0 {
		o = S
		goto P
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aM
P:
	if o == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[33])))
	if int32(uint32(w)>>16) != o {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + aN
	U = w & 65535
	V = U << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bJ
	co = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = co
Q:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bM
	if base.I32_wrap_i64(ag) != 72 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	cp = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aP = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cp))))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aP)
	x = b + 512
k:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	cq = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(cq, float64(-1))
S:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	Fn9878(m, b+480, b+64, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	Fn9870(m, b+2688, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto C
T:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	aE = Fn10149(m, b+272, b+256)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 1 {
		goto x
	}
	goto f
v:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	Fn9872(m, b+2688, b+288)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ad
	if ac != ad {
		goto T
	}
	am = al
	goto w
F:
	i = base.I32_trunc_sat_f64_u(cj)
	goto G
h:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	Fn9162(m, b+2688, b+176, 289144, 4192872)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto I
J:
	k = base.I32_trunc_sat_f64_u(cl)
	goto K
i:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	Fn9162(m, b+2688, b+160, 463288, 4192944)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto M
N:
	n = base.I32_trunc_sat_f64_u(cn)
	goto O
j:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	Fn9162(m, b+2688, b+144, 463288, 4193016)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto Q
R:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	Fn9872(m, b+512, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(ah) != 4 {
		goto U
	}
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	bP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn9070(m, b+496, 1, b+96, b+80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto S
U:
	if ah == 1 {
		x = b + 512
		goto k
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	Fn9067(m, b+2688, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	x = b + 2688
	goto k
y:
	p = base.I32_trunc_sat_f64_u(cr)
	goto z
g:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	Fn9162(m, b+2688, b+240, 289144, 4193088)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto B
D:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto E
}
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, al, d, h, c, am, an, ao, i, ap, aq int32
	var ar, j, as, at, au, k, av, aw, l, ax, ay, az, n, aA, aB, aC int32
	var o, aD, aE, aF, p, aG, aH, aI, aJ, q, aK, aL, aM, r, aN, aO int32
	var aP, s, aQ, aR, aS, aT, aU, aV, aW, aX, t, aY, aZ, a0 int32
	var e, u, a1, a2, v, w, a3, a4, a5, a6, x, a7, a8, y, z, a9 int64
	var ba, A, B, bb, bc, C, D, bd, be, E, F, bf, bg, G, H, bh int64
	var bi, I, J, bj, bk, K, L, bl, bm, N, O, bn, bo, P, Q, bp int64
	var bq, R, S, br, bs, T, U, bt, bu, V, W, X, bv, bw, bx, by int64
	var Y, bz, bA, bB, Z, aa, bC, bD, ab, ac, bE, f, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var ad, ae, bT, bU, bV, g, af, bW float64
	ag = m.G0
	b = ag - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+1008)) < 131073 {
		goto f
	}
	Fn8678(m, b+1008)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(u+-1) {
		goto g
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto e
	}
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a6
	Fn10157(m, b+992, b+640, 97528, 2652000)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+992))
	c = h + base.I32_trunc_sat_f64_u(bT)
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	switch am + -10 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
	case 9:
		goto q
	case 11:
		goto r
	}
a:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto s
	}
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 3056
	return
d:
	return
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto t
	}
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if u == 0 {
		goto e
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	aj = Fn10003(m, b+656)
	a = m.M
	if aj != 0 {
		goto h
	}
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(ab == 0) == 0 {
		goto u
	}
	g = float64(1)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = g
	af = float64(0)
	if base.F64_gt(g, af)|base.F64_lt(g, af) != 0 {
		goto w
	}
	t = h + l1
	bW = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bW
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	bE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	Fn10157(m, b+944, b+160, 6328, 2652144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn9876(m, b+720, b+144, b+128, b+112, b+96)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bM
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto x
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
y:
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	Fn10157(m, b+720, b+336, 98312, 2652072)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bU
	Y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	bz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	aV = Fn10129(m, b+320, 105496, 7)
	a = m.M
	if aV != 0 {
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	aW = Fn10129(m, b+304, 102208, 10)
	a = m.M
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto z
	}
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	Fn10004(m, l0, b+288, b+272)
	a = m.M
	goto c
A:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	bt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	V = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	aS = Fn10130(m, b+256, b+240)
	a = m.M
	if aS != 0 {
		goto b
	}
	goto a
B:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	T = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	aR = Fn10130(m, b+368, b+352)
	a = m.M
	if aR != 0 {
		goto y
	}
	goto a
n:
	if d != 195 {
		goto C
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = aO
D:
	if s != 84 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	R = 4681734804721369088
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	aQ = Fn10130(m, b+624, b+608)
	a = m.M
	if aQ == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto E
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = aL
F:
	if r != 84 {
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	P = 4681754595930669056
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	aN = Fn10130(m, b+592, b+576)
	a = m.M
	if aN == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto G
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = aI
H:
	if q != 84 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	bl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bm
	N = 4681752946663227392
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	aK = Fn10130(m, b+560, b+544)
	a = m.M
	if aK == 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto I
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = aE
J:
	if p != 84 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	bh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	I = 4681984393860874240
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	aG = Fn10130(m, b+528, b+512)
	a = m.M
	if aG != 0 {
		goto b
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	bj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	K = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	aH = Fn10130(m, b+496, b+480)
	a = m.M
	if aH == 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto K
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aB
L:
	if o != 79 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	G = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	aD = Fn10130(m, b+464, b+448)
	a = m.M
	if aD == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto M
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = ay
N:
	if n != 65 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	bd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	E = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	aA = Fn10130(m, b+432, b+416)
	a = m.M
	if aA == 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto O
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = av
P:
	if l != 65 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	bb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	C = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	ax = Fn10130(m, b+400, b+384)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto Q
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = at
R:
	switch k&65535 + -80 {
	case 0:
		goto B
	default:
		goto a
	case 2:
		goto A
	}
o:
	if d != 195 {
		goto S
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = aq
T:
	if j != 77 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	A = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	as = Fn10130(m, b+224, b+208)
	a = m.M
	if as == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto U
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = an
V:
	if i != 73 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	y = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	ap = Fn10130(m, b+192, b+176)
	a = m.M
	if ap == 0 {
		goto a
	}
	goto b
U:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = ao
	goto V
S:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = ar
	goto T
Q:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = au
	goto R
O:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aw
	goto P
M:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = az
	goto N
K:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = aC
	goto L
I:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aF
	goto J
G:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aJ
	goto H
E:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = aM
	goto F
C:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = aP
	goto D
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
u:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(ab == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bV) == 0))
	goto v
x:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto c
}
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, aA, aB, e, l, G, q, d, H, aC, aD int32
	var I, aE, r, aF, aG, aH, J, aI, aJ, aK, n, f, aL, K, L, s int32
	var aM, aN, aO, N, aP, aQ, aR, O, t, aS, aT, aU, P, aV, aW, aX int32
	var aY, aZ, u, a0, a1, a2 int32
	var c, a3, a4, a5, a6, Q, R, a7, a8, a9, ba, g, bb, bc, bd, be int64
	var h, S, T, bf, bg, bh, bi, bj, U, V, W, bk, X, bl, bm, v int64
	var Y, Z, bn, bo, aa, ab, w, ac, k, i, bp, x, ad, bq, y, ae int64
	var af, br, bs, ag, ah, bt, bu, z, bv, A, o, j, ai, aj, bw, bx int64
	var ak, al, by, bz, bA, bB, bC, bD, bE, bF, bG, am, B, bH, an, bI int64
	var bJ, ao, C, D, bK, bL, ap, p, aq, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV int64
	var bW, bX, ar, as, bY, at, bZ, b0, au, b1, E, b2, b3, b4, b5, F float64
	var b6, b7 float64
	av = m.G0
	b = av - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aw-(b+800)) < 131073 {
		goto l
	}
	Fn8678(m, b+800)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
l:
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
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	Fn10157(m, b+784, b+464, 127048, 5910432)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	Fn10157(m, b+768, b+448, 622128, 5910504)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	bW = *(*float64)(unsafe.Add(a, uint32(b)+768))
	R = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	if R == 72 {
		goto s
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	Fn9115(m, b+752, b+432)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	Fn10116(m, b+416)
	a = m.M
s:
	aB = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = e + l1
	G = base.I32_trunc_sat_f64_u(bW)
	q = e + G
	d = aB
t:
	if R != 72 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H <= d {
		goto c
	}
	if uint32(H) <= uint32(d) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aC) <= uint32(d) {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aD+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bk
	if base.I32_wrap_i64(W) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(G)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	Fn9424(m, b+720, b+352, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
w:
	n = d + 1
f:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bm
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	at = *(*float64)(unsafe.Add(a, uint32(b)+736))
	f = base.I32_wrap_i64(Y)
	if uint32(f+-80) < 12 {
		y = v
		goto m
	}
	Z = 0
	if f == 72 {
		k = Z
		goto n
	}
	if f == 195 {
		k = Z
		goto n
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	Fn9115(m, b+624, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	Fn10116(m, b+320)
	a = m.M
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	K = base.I32_trunc_sat_f64_u(bZ)
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ac = w & 4294967295
	if ac != 0 {
		goto o
	}
	if K != 0 {
		goto o
	}
	k = w
n:
	if f != 72 {
		y = k
		goto m
	}
	L = base.I32_trunc_sat_f64_u(at)
	s = e + L
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aO)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto x
	}
	E = base.F64_reinterpret_i64(i)
	A = 1
	o = k
p:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = E
	if f != 72 {
		goto y
	}
	O = base.I32_trunc_sat_f64_u(at)
	t = e + O
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aS) < 2 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aT) <= 1 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aU)+8))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bH
	if base.I32_wrap_i64(B) != 0 {
		ao = B
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(O)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	bI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	Fn9424(m, b+672, b+128, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	ao = bJ
A:
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	u = 0
	F = b5
	C = ao
	D = o
q:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = F
	if D != 0 {
		goto B
	}
	if u == 0 {
		goto C
	}
B:
	Fn10117(m)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	Fn9116(m, b+624, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
C:
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(l)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	b6 = *(*float64)(unsafe.Add(a, uint32(l)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b6
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	b7 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b7
	bM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	Fn9876(m, b+640, b+96, b+80, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn9901(m, b+624, b+32, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		d = n
		goto t
	}
a:
	return
d:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = V
	goto e
c:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bh != 0 {
		goto D
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	Fn9116(m, b+624, b+368)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
E:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2848
	return
u:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	Fn9207(m, b+624, b+400)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = be
	bX = *(*float64)(unsafe.Add(a, uint32(b)+752))
	r = e + base.I32_trunc_sat_f64_u(bX)
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aF) < 3 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aG) <= 2 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aH)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
j:
	T = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(T+-1) {
		goto G
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+592))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		n = d
		goto f
	}
	goto c
v:
	if g&4398046511104 != 0 {
		I = b + 624
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
i:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = S
	goto j
F:
	if h&4398046511104 != 0 {
		J = b + 592
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
G:
	if T == 0 {
		n = d
		goto f
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	aI = Fn10003(m, b+384)
	a = m.M
	if aI == 0 {
		n = d
		goto f
	}
	goto c
g:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	goto h
o:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	Fn9207(m, b+624, b+288)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bD
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b3
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9207(m, b+624, b+272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	u = base.B2i32(ac == 0) | base.B2i32(K != 0)
	F = b4
	C = bG
	D = w
	goto q
k:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	E = b1
	A = bv
	o = z
	goto p
m:
	if f&-129 != 67 {
		goto H
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = af
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn9060(m, b+624, b+224, b+208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = y
	goto k
b:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(L)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	Fn9424(m, b+624, b+304, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = k
	goto k
x:
	if i&4398046511104 == 0 {
		goto I
	}
	N = b + 624
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	au = b0
	x = bp
J:
	if base.I32_wrap_i64(x) != 0 {
		E = au
		A = x
		o = k
		goto p
	}
	goto b
I:
	au = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	x = int64(uint64(i)>>43) & 255
	goto J
H:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	Fn9878(m, b+624, b+256, b+240)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	z = y
	goto k
y:
	if f&-129 != 67 {
		goto K
	}
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn9060(m, b+624, b+160, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
r:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	u = 0
	F = b2
	C = bA
	D = o
	goto q
z:
	if j&4398046511104 != 0 {
		P = b + 624
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
K:
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	by = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+624, b+192, b+176)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn3109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, ak, al, am, an, ao, d, h, c, ap, aq, ar, i, as, at int32
	var au, j, av, aw, ax, ay, k, az, aA, aB, aC, aD, aE, aF, l, aG int32
	var aH, aI, aJ, n, aK, aL, aM, o, aN, aO, aP, aQ, aR, p, aS, aT int32
	var aU, q, aV, aW, r, aX, aY, aZ int32
	var e, s, a0, a1, t, u, a2, a3, a4, a5, v, a6, a7, w, x, a8 int64
	var a9, y, z, ba, bb, A, B, bc, bd, C, D, be, bf, E, F, bg int64
	var bh, G, H, bi, bj, I, J, bk, bl, K, L, bm, bn, N, O, bo int64
	var bp, P, Q, bq, br, R, S, bs, bt, T, U, bu, bv, V, W, bw int64
	var bx, X, Y, by, bz, Z, aa, bA, bB, ab, ac, ad, bC, bD, ae, af int64
	var bE, f, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var ag, ah, bT, bU, g, ai, bV float64
	aj = m.G0
	b = aj - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+1088)) < 131073 {
		goto f
	}
	Fn8678(m, b+1088)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(s+-1) {
		goto g
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto e
	}
h:
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a5
	Fn10157(m, b+1072, b+688, 97528, 2668560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	c = h + base.I32_trunc_sat_f64_u(bT)
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ap + -10 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 11:
		goto p
	}
a:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 0 {
		goto q
	}
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 3136
	return
d:
	return
e:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto r
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if s == 0 {
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	am = Fn10003(m, b+704)
	a = m.M
	if am != 0 {
		goto h
	}
	goto e
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(ae == 0) == 0 {
		goto s
	}
	g = float64(1)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = g
	ai = float64(0)
	if base.F64_gt(g, ai)|base.F64_lt(g, ai) != 0 {
		goto u
	}
	r = h + l1
	bV = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bV
	af = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	Fn10157(m, b+1040, b+160, 6328, 2668632)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn9876(m, b+736, b+144, b+128, b+112, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bM
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto v
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
p:
	if d != 195 {
		goto w
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = aT
x:
	if q != 84 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	ab = 4682163064500387840
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	aV = Fn10130(m, b+672, b+656)
	a = m.M
	if aV != 0 {
		goto b
	}
	goto a
i:
	if d != 195 {
		goto y
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = aQ
z:
	if p != 84 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	by = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	Z = 4682161964988760064
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	aS = Fn10130(m, b+640, b+624)
	a = m.M
	if aS == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto A
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aL
B:
	if o != 84 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = S
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
	T = 4682157017186435072
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	aN = Fn10130(m, b+608, b+592)
	a = m.M
	if aN != 0 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	V = 4682158666453876736
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	aO = Fn10130(m, b+576, b+560)
	a = m.M
	if aO != 0 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = W
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	X = 4682160315721318400
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	aP = Fn10130(m, b+544, b+528)
	a = m.M
	if aP != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto C
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aI
D:
	if n != 84 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	R = 4682155367918993408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	aK = Fn10130(m, b+512, b+496)
	a = m.M
	if aK != 0 {
		goto b
	}
	goto a
o:
	if d != 195 {
		goto E
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = aE
F:
	if l != 84 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	N = 4682152069384110080
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	aG = Fn10130(m, b+480, b+464)
	a = m.M
	if aG != 0 {
		goto b
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	P = 4682153718651551744
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	aH = Fn10130(m, b+448, b+432)
	a = m.M
	if aH != 0 {
		goto b
	}
	goto a
m:
	if d != 195 {
		goto G
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ax
H:
	if k != 84 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = B
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	C = 4682143823046901760
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	az = Fn10130(m, b+416, b+400)
	a = m.M
	if az != 0 {
		goto b
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	be = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	E = 4682145472314343424
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	aA = Fn10130(m, b+384, b+368)
	a = m.M
	if aA != 0 {
		goto b
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	G = 4682147121581785088
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	aB = Fn10130(m, b+352, b+336)
	a = m.M
	if aB != 0 {
		goto b
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	I = 4682148770849226752
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	aC = Fn10130(m, b+320, b+304)
	a = m.M
	if aC != 0 {
		goto b
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	K = 4682150420116668416
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	aD = Fn10130(m, b+288, b+272)
	a = m.M
	if aD != 0 {
		goto b
	}
	goto a
n:
	if d != 195 {
		goto I
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = at
J:
	if j != 84 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	y = 4682140524512018432
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	av = Fn10130(m, b+256, b+240)
	a = m.M
	if av != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = z
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	A = 4682142173779460096
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	aw = Fn10130(m, b+224, b+208)
	a = m.M
	if aw != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto K
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = aq
L:
	if i != 84 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	w = 4682133927442251776
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	as = Fn10130(m, b+192, b+176)
	a = m.M
	if as != 0 {
		goto b
	}
	goto a
K:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = ar
	goto L
I:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = au
	goto J
G:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ay
	goto H
E:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aF
	goto F
C:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = aJ
	goto D
A:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = aM
	goto B
y:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aR
	goto z
w:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aU
	goto x
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
s:
	bU = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(ae == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bU) == 0))
	goto t
v:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto c
}
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, aq, g, d, ar, e, c, t, as, u, j, at, v int32
	var au, av, aw, ax, ay, az, aA, aB, aC, w, x, aD, y, z, aE, A int32
	var B, aF, C, D, aG, E, F, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ int32
	var f, aR, aS, G, aT, aU, aV, H, I, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, J, a4, a5, a6, a7, a8, K, a9, ba, bb, L, k, bc, N, O int64
	var l, bd, P, Q, n, be, R, S, o, bf, T, U, p, bg, V, W int64
	var X, h, Y, Z, bh, bi, aa, ab, ac, q, bj, bk, bl, ad, ae, af int64
	var i, ag, ah, bm, bn, ai, aj, ak, r, bo, bp, bq, al, s, br, am int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH float64
	var bI float64
	_ = aq
	an = m.G0
	b = an - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+912)) < 131073 {
		goto b
	}
	Fn8678(m, b+912)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	aq = 0
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	d = Fn10114(m, l1, 12)
	a = m.M
	ar = Fn10113(m, g+4333, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + e
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ar)
	Fn10056(m, d)
	a = m.M
	as = Fn10113(m, g+4361, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(as)
	Fn10056(m, d)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	u = 2
	Fn9120(m, b+880, u)
	a = m.M
	bs = *(*float64)(unsafe.Add(a, uint32(b)+880))
	j = e + base.I32_trunc_sat_f64_u(bs)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(at)
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if v != 0 {
		goto c
	}
	au = Fn10115(m, 503392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(au)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	aT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	Fn9394(m, b+784, b+544, 2306400, b+528)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	I = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = I
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	Fn9304(m, b+784, b+512, b+496, b+480)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn10113(m, g+4338, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	Fn9166(m, b+896, b+464, 503416, b+448, 4381440, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	bt = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bt
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	Fn9166(m, b+784, b+432, 503560, b+416, 4382304, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a8
	aB = Fn10113(m, g+4343, d)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aB)
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	Fn9166(m, b+784, b+400, 504096, b+384, 4383816, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(w)
	x = e + w
	L = int64(*(*uint8)(unsafe.Add(a, uint32(x)+3312)))
	bu = *(*float64)(unsafe.Add(a, uint32(x)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	Fn9881(m, b+784, b+368, b+352)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+784))
	N = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bv
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(y)
	z = e + y
	O = int64(*(*uint8)(unsafe.Add(a, uint32(z)+3328)))
	bw = *(*float64)(unsafe.Add(a, uint32(z)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = O
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	bd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	Fn9881(m, b+784, b+336, b+320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+784))
	P = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bx
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(A)
	B = e + A
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(B)+3344)))
	by = *(*float64)(unsafe.Add(a, uint32(B)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	be = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	Fn9881(m, b+784, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+784))
	R = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = bz
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(C)
	D = e + C
	S = int64(*(*uint8)(unsafe.Add(a, uint32(D)+3360)))
	bA = *(*float64)(unsafe.Add(a, uint32(D)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bA
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	Fn9881(m, b+832, b+272, b+256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bB
	T = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(E)
	F = e + E
	U = int64(*(*uint8)(unsafe.Add(a, uint32(F)+3376)))
	bC = *(*float64)(unsafe.Add(a, uint32(F)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	Fn9881(m, b+784, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+784))
	V = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bD
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	W = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	Fn9127(m, b+784, b+208, b+192, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bE
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	Fn10157(m, b+784, b+160, 486280, 4383888)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aa
	aK = Fn10113(m, g+4346, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aK)
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn9870(m, b+784, b+144, b+128, b+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bF
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	ae = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn9127(m, b+784, b+96, b+80, b+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bG
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn10157(m, b+784, b+48, 486280, 4386120)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ai
	aO = Fn10113(m, g+4351, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aO)
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	bo = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	Fn9870(m, b+784, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+784))
	al = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bH
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	Fn9120(m, b+784, 2)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = s
	br = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = br
	bI = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = bI
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 2960
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(v)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, Z, e, d, aa, ab, ac, ad, ae, af, i, j, q int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, r, o, as, at int32
	var h, p, s, f, au, av, t, aw, ax, u, g, v, ay, az, aA int32
	var c, w, x, y, k, z, A, aB, aC, aD, aE, B, C, D, E, aF int64
	var aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, G, H, aP, aQ, aR, aS int64
	var aT, aU, l, aV, aW, I, J, n, aX, aY, aZ, a0, K, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, L int64
	var bj, bk, N, O, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, P, Q int64
	var bv, bw, bx, by, bz, bA, bB, R, S, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, T int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, U, V, bX, bY float64
	W = m.G0
	b = W - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+1024)) < 131073 {
		goto c
	}
	Fn8678(m, b+1024)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w
	x = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	Fn9121(m, b+1008, b+704, b+688, b+672)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	bN = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bN
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	bO = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bO
	aB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	aE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	Fn9876(m, b+960, b+656, b+640, b+624, b+608)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if ab != 72 {
		goto d
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ac = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bP))+12))
	if ac == 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	Fn10157(m, b+912, b+528, 111680, 6103464)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	aF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	Fn9870(m, b+800, b+512, b+496, b+480)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bQ
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	Fn9881(m, b+800, b+416, b+400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bR
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	bS = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bS
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	Fn9876(m, b+800, b+384, b+368, b+352, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = K
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a1
	if base.I32_wrap_i64(K) != 72 {
		goto h
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+960))
	al = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bT))+12))
	if al == 0 {
		goto i
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	Fn10157(m, b+928, b+272, 212544, 6103536)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	Fn9881(m, b+800, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	bU = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bU
k:
	bV = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bV
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	bj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	Fn10157(m, b+800, b+208, 487464, 6103608)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bk
	bW = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bW
	U = *(*float64)(unsafe.Add(a, uint32(b)+944))
	N = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	V = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	O = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if O != 1 {
		goto l
	}
	h = base.B2i32(N == 1) & base.F64_eq(U, V)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_s(h)
	p = Fn10106(m, 0, 2)
	a = m.M
	s = 3
	Fn9120(m, b+800, s)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bu
	bX = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = e + base.I32_trunc_sat_f64_u(bX)
	au = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(au)
	av = 1799
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = P
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if t != 0 {
		goto m
	}
	aw = Fn10115(m, 893864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aw)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	Fn9394(m, b+800, b+128, 2611680, b+112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
n:
	by = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	Fn10112(m, p, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+p))) = 1
	u = 4
	Fn9120(m, b+800, u)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	bY = *(*float64)(unsafe.Add(a, uint32(b)+928))
	g = e + base.I32_trunc_sat_f64_u(bY)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 122161091
	R = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695925170508922880
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = R
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	if v != 0 {
		goto o
	}
	ay = Fn10115(m, 893904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ay)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	bC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	Fn9394(m, b+800, b+80, 2611752, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
p:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	Fn9876(m, b+800, b+48, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
		m.G0 = b + 3072
		return
	}
a:
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	Fn10157(m, b+880, b+592, 111680, 6323208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	Fn9870(m, b+944, b+576, b+560, b+544)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
e:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	i = Fn10049(m, af, 72)
	a = m.M
	j = e + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	Fn10109(m, i, q, b+464)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(i)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	aL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	Fn9301(m, b+800, b+448, b+432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
h:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	Fn10157(m, b+896, b+320, 212544, 6323280)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	Fn9881(m, b+800, b+304, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bi
	goto k
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	Fn8734(m, b+800, b+224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
l:
	r = base.I32_wrap_i64(N)
	o = base.I32_wrap_i64(O)
	if o&-129 != 67 {
		goto q
	}
	if r&-129 == 67 {
		bl = *(*int64)(unsafe.Add(a, uint32(b)+952))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
		bo = *(*int64)(unsafe.Add(a, uint32(b)+1016))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
		as = Fn10130(m, b+160, b+144)
		a = m.M
		h = as
		goto b
	}
q:
	if o != r {
		h = 0
		goto b
	}
	if o == 4 {
		bp = *(*int64)(unsafe.Add(a, uint32(b)+952))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
		bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
		br = *(*int64)(unsafe.Add(a, uint32(b)+1008))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
		bs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
		at = Fn10146(m, b+192, b+176)
		a = m.M
		h = base.B2i32(at == 0)
		goto b
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(V))
	goto b
m:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	goto p
}
func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var Z, a, aa, ab, r, d, h, ac, i, k, ad, s, t, u, ae, af int32
	var ag, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, l, ar, as, v int32
	var w, f, x, n, at, au, av, y, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE int32
	var c, aF, aG, aH, aI, aJ, aK, z, A, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, B, a3, a4, a5, C int64
	var a6, a7, D, a8, a9, ba, E, F, G, bb, bc, bd, be, bf, bg, H int64
	var bh, bi, bj, g, bk, o, I, bl, bm, p, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, J, bN, K, L, bO, bP, N, O, bQ, bR, P, Q int64
	var bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, R, S, T, U, b1, e, V, b2, b3, b4, W, X, b5 float64
	var b6, b7, Y, b8, q, b9 float64
	Z = m.G0
	a = Z - 2848
	m.G0 = a
	if 33030144 <= uint32(a+800) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aa-(a+800)) < 131073 {
		goto d
	}
	Fn8678(m, a+800)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	aF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aG
	r = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	bY = *(*float64)(unsafe.Add(b, uint32(l2)))
	aH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aH == 7 {
		goto m
	}
	h = r
n:
	if h == 0 {
		i = r
		goto o
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(d+h)+6)))
	i = ac
o:
	if i == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(d+i<<2&28)+uint32(_consts[41])))
	if int32(uint32(k)>>16) != i {
		goto e
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d+h)+12))
	s = d + ad
	t = k & 65535
	u = t << 3
	aI = int64(*(*uint8)(unsafe.Add(b, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aI
	bZ = *(*float64)(unsafe.Add(b, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = bZ
p:
	z = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = z
	aL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aM
	Fn10157(m, a+720, a+528, 183536, 6123264)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aQ
	Fn10157(m, a+688, a+512, 593160, 6123336)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aU = *(*int64)(unsafe.Add(b, uint32(l2)))
	aV = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aT
	Fn9876(m, a+784, a+496, a+480, a+464, a+448)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a0
	Fn10157(m, a+768, a+432, 430584, 6123408)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(a)+776))
	if aj != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+768))
	ak = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(b0))))
	R = base.F64_convert_i32_u(ak)
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = R
	T = R
r:
	if base.F64_eq(T, float64(0)) != 0 {
		goto f
	}
g:
	j = d + l1
	U = base.F64_convert_i32_u(l1)
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+704))
	C = a5
	e = float64(0)
	V = b1
s:
	a6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a7
	Fn10157(m, a+608, a+400, 430584, 6123480)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = D
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a8
	if base.I32_wrap_i64(D) != 72 {
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 1
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+752))
	an = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(b2))))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(an)
	l = a + 736
h:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	b4 = *(*float64)(unsafe.Add(b, uint32(l)))
	W = base.F64_add(b4, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = W
	X = W
u:
	if base.F64_lt(e, X) == 0 {
		goto v
	}
	H = int64(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	b5 = *(*float64)(unsafe.Add(b, uint32(j)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = H
	bh = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bh
	Fn10157(m, a+672, a+192, 683096, 6123552)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bj
	Fn10157(m, a+656, a+176, 430584, 6123624)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = e
	v = *(*int32)(unsafe.Add(b, uint32(a)+664))
	if v != 72 {
		goto w
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(e)
x:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+656))
	x = base.I32_trunc_sat_f64_u(b6)
	n = d + x
	at = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(at) <= uint32(f) {
		goto b
	}
	au = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(au) <= uint32(f) {
		goto b
	}
	av = *(*int32)(unsafe.Add(b, uint32(n)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+av+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	p = 1
	q = base.F64_reinterpret_i64(g)
k:
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = q
c:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a))) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bK
	Fn9876(m, a+608, a+48, a+32, a+16, a)
	b = m.M
	aA = m.ExcPending
	if aA == 0 {
		bL = *(*int64)(unsafe.Add(b, uint32(a)+616))
		*(*int64)(unsafe.Add(b, uint32(a)+792)) = bL
		bM = *(*int64)(unsafe.Add(b, uint32(a)+608))
		*(*int64)(unsafe.Add(b, uint32(a)+784)) = bM
		C = 37
		e = base.F64_add(e, float64(1))
		V = U
		goto s
	}
a:
	return
m:
	h = base.I32_trunc_sat_f64_u(bY)
	goto n
e:
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aK
	Fn9162(m, a+608, a+544, 682312, 6123192)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto p
l:
	m.G0 = a + 2848
	return
f:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a4
	goto l
z:
	if base.I32_wrap_i64(B) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto g
	}
	goto f
q:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a2
	Fn9872(m, a+752, a+416)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+752))
	B = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if B != 1 {
		goto z
	}
	T = S
	goto r
v:
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = U
	J = int64(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	b9 = *(*float64)(unsafe.Add(b, uint32(j)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = J
	bN = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bN
	Fn10157(m, a+608, a+320, 683096, 6123696)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = K
	bO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bP
	Fn10157(m, a+704, a+304, 430584, 6123768)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = O
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bR
	Fn9940(m, a+608, a+288, a+272)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Q
	bS = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	Fn9876(m, l0, a+256, a+240, a+224, a+208)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto l
t:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ba
	Fn9872(m, a+736, a+384)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if base.I32_wrap_i64(E) != 4 {
		goto A
	}
	F = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = G
	bb = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = G
	Fn9070(m, a+608, 1, a+352, a+336)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = be
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+720))
	X = b3
	goto u
A:
	if E == 1 {
		l = a + 736
		goto h
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bg
	Fn9067(m, a+608, a+368)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = a + 608
	goto h
w:
	if v&-129 != 67 {
		goto B
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bu
	Fn9060(m, a+608, a+128, a+112)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bw
	goto c
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto C
	}
	w = 0
D:
	f = w
	goto x
C:
	w = -1
	goto D
j:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bq
	Fn9878(m, a+624, a+96, a+80)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(x)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	bl = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bl
	Fn9424(m, a+608, a+64, f)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+616))
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+608))
	p = bm
	q = b8
	goto k
y:
	if g&4398046511104 == 0 {
		goto E
	}
	y = a + 608
	*(*int64)(unsafe.Add(b, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bk = *(*int64)(unsafe.Add(b, uint32(a)+616))
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+608))
	o = bk
	Y = b7
F:
	if base.I32_wrap_i64(o) != 0 {
		p = o
		q = Y
		goto k
	}
	goto b
E:
	o = int64(uint64(g)>>43) & 255
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto F
B:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bA
	Fn9878(m, a+608, a+160, a+144)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bC
	goto c
}
func Fn4136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var V, a, W, X, Y, Z, aa, o, e, f, ab, g, i, ac, p, q int32
	var r, ad, ae, af, ag, ah, ai, aj, j, ak, al, am, an, ao, ap, k int32
	var aq, ar, l, as, at, n, au, av, aw int32
	var c, d, ax, ay, az, aA, aB, aC, aD, aE, s, t, aF, aG, h, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, u, v, w int64
	var x, y, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, D, bg, bh, E, F int64
	var bi, bj, bk, bl, bm, bn, G, H, bo, bp, I, bq, J, K, br, bs int64
	var bt, bu, bv, bw, L, N, bx, by, bz, bA, O, P, bB, bC, bD, bE int64
	var bF, bG, Q, R, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var S, bR, bS, bT, bU, bV, T, U, bW, bX, bY float64
	_ = Y
	V = m.G0
	a = V - 2896
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto h
	}
	W = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(W-(a+848)) < 131073 {
		goto h
	}
	Fn8678(m, a+848)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	S = *(*float64)(unsafe.Add(b, uint32(l3)))
	d = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Y = base.B2i32(d == c)
	if d == c {
		goto c
	}
	if d != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto c
	}
l:
	ax = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ay
	Fn10157(m, a+784, a+544, 521472, 4450632)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aA
	aa = Fn10129(m, a+528, 521488, 3)
	b = m.M
	if aa == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 0
	o = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	bR = *(*float64)(unsafe.Add(b, uint32(l2)))
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aB == 7 {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = o
		goto o
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(e+f)+6)))
	g = ab
o:
	if g == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(e+g<<2&28)+uint32(_consts[42])))
	if int32(uint32(i)>>16) != g {
		goto i
	}
	ac = *(*int32)(unsafe.Add(b, uint32(e+f)+12))
	p = e + ac
	q = i & 65535
	r = q << 3
	aC = int64(*(*uint8)(unsafe.Add(b, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aC
	bS = *(*float64)(unsafe.Add(b, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = bS
p:
	s = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	aF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aG
	Fn9881(m, a+816, a+496, a+480)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
q:
	u = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = v
	w = 4692705731743318016
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = u
	Fn9233(m, a+720, a+384, a+368)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = y
	aV = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aV
	j = base.I32_wrap_i64(y)
	if j < 6 {
		goto d
	}
	bT = *(*float64)(unsafe.Add(b, uint32(a)+768))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bT) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = z
	aW = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aX
	A = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = z
	Fn9293(m, a+752, a+352, a+336)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
r:
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = B
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a1
	C = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = B
	Fn9233(m, a+736, a+320, a+304)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if a2 != 1 {
		goto j
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if a3 != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 1
	bU = *(*float64)(unsafe.Add(b, uint32(a)+736))
	bV = *(*float64)(unsafe.Add(b, uint32(a)+816))
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_add(bU, bV)
s:
	if d == c {
		goto b
	}
	if d != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto b
	}
t:
	if base.I32_wrap_i64(d) != 9 {
		goto u
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a9
	Fn9492(m, a+720, a+240)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bb
v:
	D = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if 1 < uint64(D+-1) {
		goto w
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+784))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto k
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(a)+808))
	if n < 6 {
		goto e
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bY) == 0) != 0 {
		goto e
	}
	if n|128 == 195 {
		goto e
	}
	O = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = P
	bB = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = P
	Fn9293(m, a+720, a+80, a+64)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bE
x:
	Q = 4692706968693899264
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = R
	bH = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bI
	Fn9233(m, a+720, a+48, a+32)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bK
y:
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aw == 0 {
		goto z
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bO
	Fn10004(m, l0, a+16, a)
	b = m.M
A:
	m.G0 = a + 2896
	return
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 4692705456865411072
	af = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if af != 81 {
		goto B
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = h
	aH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	Fn9110(m, a+720, a+416, a+400)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aK
C:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aU
	goto q
m:
	f = base.I32_trunc_sat_f64_u(bR)
	goto n
i:
	aD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aE
	Fn9162(m, a+720, a+512, 521616, 4450704)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
B:
	aL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aM
	Fn10157(m, a+768, a+464, 521528, 6252000)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aQ
	Fn9881(m, a+720, a+448, a+432)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aS
	goto C
d:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aZ
	goto r
j:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a7
	Fn9558(m, a+800, a+288, a+272)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto s
u:
	bc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bd
	Fn10157(m, a+720, a+256, 49360, 4450776)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bf
	goto v
k:
	k = *(*int32)(unsafe.Add(b, uint32(a)+808))
	if k < 6 {
		goto f
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bW) == 0) != 0 {
		goto f
	}
	if k|128 == 195 {
		goto f
	}
	E = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = F
	bi = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	Fn9293(m, a+720, a+208, a+192)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bl
D:
	G = 4692706693815992320
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	bo = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bp
	Fn9233(m, a+720, a+176, a+160)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = I
	bq = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bq
	l = base.I32_wrap_i64(I)
	if l < 6 {
		goto g
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bX) == 0) != 0 {
		goto g
	}
	if l|128 == 195 {
		goto g
	}
	J = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = K
	br = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	Fn9293(m, a+720, a+144, a+128)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bu
E:
	L = 4692706831254945792
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = N
	bx = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	Fn9233(m, a+720, a+112, a+96)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bA
	goto y
w:
	if D == 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bh
	ap = Fn10003(m, a+224)
	b = m.M
	if ap == 0 {
		goto b
	}
	goto k
f:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bn
	goto D
g:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bw
	goto E
e:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bG
	goto x
z:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bQ
	goto A
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, d, g, e, am, an, s, h, ao, i, n, ap, t int32
	var u, v, aq, ar, as, at, au, av, aw, ax, ay, az, w, f, aA, j int32
	var o, aB, x, y, z, A, aC, aD, aE, aF, B, k, aG, l, p, aH int32
	var C, D, E, aI, aJ, aK, aL, aM, aN, F, G, aO, aP, aQ, aR, aS int32
	var c, H, I, J, K, aT, aU, L, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var N, O, P, a3, a4, a5, a6, a7, a8, a9, Q, ba, bb, bc, bd, q int64
	var be, bf, bg, bh, bi, bj, bk, bl, R, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, r, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, S, T, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, U int64
	var bV, V, W, X, Y, bW, bX, bY, bZ, Z, aa, b0, b1, b2, b3 int64
	var b4, b5, ab, ac, b6, b7, ad, ae, af, ag, b8, b9, ah, ai, ca, cb float64
	var cc float64
	aj = m.G0
	b = aj - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+736)) < 131073 {
		goto d
	}
	Fn8678(m, b+736)
	a = m.M
	al = m.ExcPending
	if al != 0 {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 2)
	a = m.M
	e = d + g
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = b4
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto p
	}
	Fn10056(m, g)
	a = m.M
p:
	b5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = b5
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto q
	}
	Fn10056(m, g)
	a = m.M
q:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	K = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	Fn9906(m, b+592, b+512, b+496)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(L+-1) {
		goto r
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(F)
	G = d + F
	U = int64(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	cc = *(*float64)(unsafe.Add(a, uint32(G)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	bV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	Fn10157(m, b+2784, b+112, 376, 3221664)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn8763(m, b+544, b+96)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	Y = 4688570880828112896
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	bW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	Fn9218(m, b+2784, b+80, b+64, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
s:
	m.G0 = b + 2800
	return
a:
	return
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aY
	s = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto u
	}
	h = s
v:
	if h == 0 {
		i = s
		goto w
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ao
w:
	if i == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[43])))
	if int32(uint32(n)>>16) != i {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	t = d + ap
	u = n & 65535
	v = u << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = a0
	b7 = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = b7
x:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	ar = *(*int32)(unsafe.Add(a, _consts[19]))
	as = Fn10113(m, ar+1850, g)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(as)
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	Fn9870(m, b+720, b+448, b+432, b+416)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	Fn10157(m, b+704, b+400, 268392, 3221016)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(Q+-1) {
		goto y
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto g
	}
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	Fn10157(m, b+2784, b+368, 268376, 3221088)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	be = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = be
	if 1 < uint64(q+-1) {
		goto z
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto i
	}
c:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bv
	Fn10157(m, b+688, b+288, 214592, 3221304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	Fn10157(m, b+2784, b+272, 127912, 3221376)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	by = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = by
	if 1 < uint64(r+-1) {
		goto A
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
B:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if aM == 0 {
		goto t
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	Fn9166(m, b+640, b+144, 127960, b+128, 3221592, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
r:
	if L == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aW
	an = Fn10003(m, b+480)
	a = m.M
	if an == 0 {
		goto b
	}
	goto e
u:
	h = base.I32_trunc_sat_f64_u(b6)
	goto v
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a2
	Fn9162(m, b+2784, b+464, 268336, 3220008)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto x
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto s
y:
	if Q == 0 {
		goto h
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	av = Fn10003(m, b+384)
	a = m.M
	if av == 0 {
		goto h
	}
	goto g
C:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	Fn10157(m, b+672, b+336, 268424, 3221160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if az == 0 {
		goto C
	}
	w = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto D
	}
	f = w
E:
	if f == 0 {
		j = w
		goto F
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	j = aA
F:
	if j == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[44])))
	if int32(uint32(o)>>16) != j {
		goto l
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+680))
	aB = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	x = d + aB
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = b9
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(z) {
		goto m
	}
	Fn10056(m, f)
	a = m.M
m:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = br
	goto c
z:
	if q == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	ax = Fn10003(m, b+352)
	a = m.M
	if ax == 0 {
		goto c
	}
	goto i
D:
	f = base.I32_trunc_sat_f64_u(b8)
	goto E
l:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	Fn9166(m, b+2784, b+320, 245536, b+304, 3221232, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto m
j:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	B = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto G
	}
	k = B
H:
	if k == 0 {
		l = B
		goto I
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aG
I:
	if l == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[45])))
	if int32(uint32(p)>>16) != l {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	C = d + aH
	D = p & 65535
	E = D << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bE
	cb = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cb
o:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	Fn10157(m, b+608, b+224, 214592, 3221520)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	bL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	Fn9876(m, b+656, b+208, b+192, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto B
A:
	if r == 0 {
		goto k
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	aF = Fn10003(m, b+256)
	a = m.M
	if aF == 0 {
		goto k
	}
	goto j
G:
	k = base.I32_trunc_sat_f64_u(ca)
	goto H
n:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	Fn9162(m, b+2784, b+240, 245008, 3221448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, b, aN, aO, T, c, p, aP, q, E, aQ, U, V, W, aR, aS int32
	var aT, X, r, aU, s, F, aV, Y, Z, aa, aW, aX, G, H, I, aY int32
	var aZ, ab, ac, ad, t, a0, u, J, a1, ae, af, ag, a2, a3, a4, K int32
	var a5, L, a6, N, a7, a8, ah, v, a9, w, O, ba, ai, aj, ak, bb int32
	var bc, bd, P int32
	var g, be, bf, bg, bh, al, am, bi, bj, an, bk, bl, bm, bn, bo, bp int64
	var Q, bq, br, bs, d, bt, bu, h, ao, bv, bw, ap, bx, by, bz, bA int64
	var aq, ar, R, bB, bC, x, bD, f, bE, bF, bG, bH, as, bI, bJ, bK int64
	var bL, at, au, av, aw, bM, bN, o, bO, bP, i int64
	var bQ, bR, ax, ay, bS, bT, bU, e, y, az, z, aA, A, aB, B, C float64
	var aC, aD, aE, bV, bW, S, aF, aG, k, aH, l, aI, aJ, D, aK, bX float64
	var bY, n, aL, j float64
	aM = m.G0
	b = aM - 2464
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+400)) < 131073 {
		goto g
	}
	Fn8678(m, b+400)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	T = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto z
	}
	p = T
A:
	if p == 0 {
		q = T
		goto B
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aP
B:
	if q == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[46])))
	if int32(uint32(E)>>16) != q {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	U = c + aQ
	V = E & 65535
	W = V << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bf
	bR = *(*float64)(unsafe.Add(a, uint32(U+W+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bR
C:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	Fn9881(m, b+320, b+272, b+256)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(an+-1) {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto c
	}
E:
	i = 2
	j = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2464
	return
a:
	return
z:
	p = base.I32_trunc_sat_f64_u(bQ)
	goto A
h:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	Fn9162(m, b+2448, b+288, 267976, 3363360)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto C
c:
	X = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto F
	}
	r = X
G:
	if r == 0 {
		s = X
		goto H
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = aU
H:
	if s == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[47])))
	if int32(uint32(F)>>16) != s {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	Y = c + aV
	Z = F & 65535
	aa = Z << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bn
	bT = *(*float64)(unsafe.Add(a, uint32(Y+aa+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bT
I:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	if Q == 0 {
		goto j
	}
	if Q != 7 {
		goto J
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto j
	}
J:
	br = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	Fn10157(m, b+2448, b+208, 97528, 3363504)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	e = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = e
	if d != 1 {
		goto K
	}
	G = base.F64_eq(e, float64(53))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	y = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = y
	az = float64(0)
	if base.F64_gt(y, az)|base.F64_lt(y, az) != 0 {
		z = y
		goto L
	}
	if d != 1 {
		goto M
	}
	H = base.F64_eq(e, float64(10))
l:
	z = base.F64_convert_i32_u(H)
L:
	aA = float64(0)
	if base.F64_gt(z, aA)|base.F64_lt(z, aA) != 0 {
		A = z
		goto N
	}
	if d != 1 {
		goto O
	}
	I = base.F64_eq(e, float64(0))
m:
	A = base.F64_convert_i32_u(I)
N:
	aB = float64(0)
	if base.F64_gt(A, aB)|base.F64_lt(A, aB) != 1 {
		goto P
	}
	ao = 2
	C = A
Q:
	aC = float64(0)
	if base.F64_gt(C, aC)|base.F64_lt(C, aC) != 1 {
		goto d
	}
	x = ao
	k = C
e:
	aH = float64(0)
	if base.F64_gt(k, aH)|base.F64_lt(k, aH) != 1 {
		goto n
	}
	f = x
	l = k
o:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	if 1 < uint64(f+-1) {
		goto R
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto f
	}
S:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = f
	if uint64(f+-1) < 2 {
		as = f
		D = l
		goto p
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	a8 = Fn10003(m, b+80)
	a = m.M
	if a8 == 0 {
		goto q
	}
	i = f
	j = l
	goto b
D:
	if an == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	aT = Fn10003(m, b+240)
	a = m.M
	if aT != 0 {
		goto E
	}
	goto c
F:
	r = base.I32_trunc_sat_f64_u(bS)
	goto G
i:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	Fn9162(m, b+2448, b+224, 245536, 3363432)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto I
q:
	ah = 0
	bX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto T
	}
	v = ah
U:
	if v == 0 {
		w = ah
		goto V
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = a9
V:
	if w == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[48])))
	if int32(uint32(O)>>16) != w {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ai = c + ba
	aj = O & 65535
	ak = aj << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bJ
	bY = *(*float64)(unsafe.Add(a, uint32(ai+ak+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bY
W:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = 4688724675017048064
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	Fn9870(m, b+2448, b+48, b+32, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = n
	if 1 < uint64(o+-1) {
		goto X
	}
	aL = float64(0)
	if base.F64_gt(n, aL)|base.F64_lt(n, aL) == 1 {
		goto s
	}
	i = o
	j = n
	goto b
p:
	aK = float64(0)
	if base.F64_gt(D, aK)|base.F64_lt(D, aK) == 1 {
		i = as
		j = D
		goto b
	}
	goto q
j:
	Fn10017(m, 42, 96968)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if base.I32_wrap_i64(d) != 1 {
		G = 0
		goto k
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(e) == 53)
	goto k
M:
	if base.I32_wrap_i64(d) != 1 {
		H = 0
		goto l
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(e) == 10)
	goto l
O:
	if base.I32_wrap_i64(d) != 1 {
		I = 0
		goto m
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(e) == 0)
	goto m
n:
	if d != 1 {
		goto Y
	}
	L = base.F64_eq(e, float64(139))
t:
	f = 2
	l = base.F64_convert_i32_u(L)
	goto o
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	a5 = Fn10003(m, b+160)
	a = m.M
	if a5 != 0 {
		f = h
		l = B
		goto o
	}
	goto n
d:
	if d != 1 {
		goto aa
	}
	ab = base.F64_eq(e, float64(103))
	if ab != 0 {
		goto u
	}
	if ab != 0 {
		goto ab
	}
	aD = float64(0)
ac:
	aG = aD
ad:
	x = 2
	k = aG
	goto e
ae:
	if h == 0 {
		goto d
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	aZ = Fn10003(m, b+176)
	a = m.M
	if aZ != 0 {
		goto Z
	}
	goto d
P:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	Fn5580(m, b+2448, b+192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = B
	if 1 < uint64(h+-1) {
		goto ae
	}
	ao = h
	C = B
	goto Q
u:
	ad = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto af
	}
	t = ad
ag:
	if t == 0 {
		u = ad
		goto ah
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = a0
ah:
	if u == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[49])))
	if int32(uint32(J)>>16) != u {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ae = c + a1
	af = J & 65535
	ag = af << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = by
	bW = *(*float64)(unsafe.Add(a, uint32(ae+ag+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bW
ai:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn10157(m, b+2448, b+128, 263592, 3363648)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = S
	if 1 < uint64(R+-1) {
		goto aj
	}
	aF = float64(0)
	K = base.F64_gt(S, aF) | base.F64_lt(S, aF) ^ 1
w:
	aG = base.F64_convert_i32_u(K)
	goto ad
aa:
	ap = 2
	if base.I32_wrap_i64(d) == 1 {
		goto ak
	}
	x = ap
	k = float64(0)
	goto e
ab:
	aD = float64(1)
	goto ac
ak:
	ac = base.I32_trunc_sat_f64_u(e)
	if ac == 103 {
		goto u
	}
	if ac == 103 {
		goto al
	}
	aE = float64(0)
am:
	x = ap
	k = aE
	goto e
al:
	aE = float64(1)
	goto am
af:
	t = base.I32_trunc_sat_f64_u(bV)
	goto ag
v:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn9162(m, b+2448, b+144, 245536, 3363576)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto ai
aj:
	if base.B2i32(R == 0) != 0 {
		K = 1
		goto w
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	a4 = Fn10003(m, b+112)
	a = m.M
	K = base.B2i32(a4 == 0)
	goto w
Y:
	if base.I32_wrap_i64(d) != 1 {
		L = 0
		goto t
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(e) == 139)
	goto t
f:
	if d != 1 {
		goto an
	}
	N = base.F64_eq(e, float64(56))
x:
	as = 2
	D = base.F64_convert_i32_u(N)
	goto p
R:
	if f == 0 {
		goto f
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	a6 = Fn10003(m, b+96)
	a = m.M
	if a6 != 0 {
		goto S
	}
	goto f
an:
	if base.I32_wrap_i64(d) != 1 {
		N = 0
		goto x
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(e) == 56)
	goto x
T:
	v = base.I32_trunc_sat_f64_u(bX)
	goto U
r:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	Fn9162(m, b+2448, b+64, 245184, 3363720)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto W
s:
	if d != 1 {
		goto ao
	}
	P = base.F64_eq(e, float64(54))
y:
	i = 2
	j = base.F64_convert_i32_u(P)
	goto b
X:
	if o == 0 {
		i = 0
		j = n
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bd = Fn10003(m, b)
	a = m.M
	if bd == 0 {
		i = o
		j = n
		goto b
	}
	goto s
ao:
	if base.I32_wrap_i64(d) != 1 {
		P = 0
		goto y
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(e) == 54)
	goto y
}
func Fn5677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var W, a, X, Y, Z, aa, e, ab, c, ac, ad, ae, i, af, ag, ah int32
	var j, ai, aj, ak, k, al, am, an, l, ao, ap, aq, n, ar, as, at int32
	var o, au, av, aw, ax, p, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var d, aU, aV, aW, aX, q, aY, aZ, r, s, a0, a1, t, u, a2, a3 int64
	var v, w, a4, a5, x, y, a6, a7, z, A, a8, a9, B, C, ba, bb int64
	var D, E, bc, bd, F, G, be, bf, H, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, I, J, bq, br, bs, bt, bu, bv, K, L, bw, bx, f int64
	var N, O, by, bz, bA, bB, P, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, Q, R, S, T, bO, bP, bQ, bR, U, bS, bT int64
	var bU, bV, bW, bX, g, V, h float64
	W = m.G0
	a = W - 3040
	m.G0 = a
	if 33030144 <= uint32(a+992) {
		goto d
	}
	X = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(X-(a+992)) < 131073 {
		goto d
	}
	Fn8678(m, a+992)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
d:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	aU = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	Fn10157(m, a+976, a+656, 3152, 4988472)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aX
	Fn10157(m, a+960, a+640, 139696, 4988544)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if e|128 != 195 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, _consts[0]))
	bU = *(*float64)(unsafe.Add(b, uint32(a)+960))
	c = ab + base.I32_trunc_sat_f64_u(bU)
	ac = *(*int32)(unsafe.Add(b, uint32(c)))
	switch ac + -7 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 6:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	}
a:
	h = float64(1)
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 3040
	return
b:
	return
c:
	h = float64(0)
	goto e
o:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = G
	be = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bf
	H = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = G
	az = Fn10130(m, a+528, a+512)
	b = m.M
	if az == 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bh
	Fn10157(m, a+944, a+496, 3152, 4988616)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bj
	Fn10157(m, a+928, a+480, 594416, 4988688)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bl
	Fn10157(m, a+912, a+464, 183536, 4988760)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bn
	Fn10157(m, a+896, a+448, 368, 4988832)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if aE != 7 {
		goto p
	}
	bV = *(*float64)(unsafe.Add(b, uint32(a)+896))
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		goto a
	}
p:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bp
	Fn10157(m, a+704, a+432, 139696, 4988904)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = I
	aG = Fn10129(m, a+416, 469880, 5)
	b = m.M
	if aG == 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = br
	Fn10157(m, a+704, a+400, 664592, 4988976)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bv
	Fn10157(m, a+704, a+384, 3152, 4989048)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = L
	bw = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	Fn9900(m, a+880, a+368, a+352)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	N = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = N
	aK = Fn10154(m, a+336, a+320)
	b = m.M
	if aK != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bB
	Fn10157(m, a+704, a+304, 111736, 4989120)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = P
	bC = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if bD != 1 {
		goto f
	}
	if P != 1 {
		goto f
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+880))
	bX = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if base.F64_lt(bW, bX) != 0 {
		goto g
	}
	goto a
n:
	if e != 195 {
		goto q
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	p = aw
r:
	if p != 66 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = E
	bc = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bd
	F = 4681477519000469504
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = E
	ay = Fn10130(m, a+624, a+608)
	b = m.M
	if ay != 0 {
		goto c
	}
	goto a
m:
	if e != 195 {
		goto s
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	o = as
t:
	switch o&65535 + -84 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto a
	}
i:
	if e != 195 {
		goto w
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	n = ap
x:
	switch n&65535 + -76 {
	case 0:
		goto o
	default:
		goto a
	case 4:
		goto y
	}
j:
	if e != 195 {
		goto z
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	l = am
A:
	if l != 76 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = w
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a5
	x = 4693365232561553408
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	ao = Fn10130(m, a+112, a+96)
	b = m.M
	if ao != 0 {
		goto c
	}
	goto a
h:
	if e != 195 {
		goto B
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	k = aj
C:
	if k != 74 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = u
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a3
	v = 4681907428046929920
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	al = Fn10130(m, a+80, a+64)
	b = m.M
	if al != 0 {
		goto c
	}
	goto a
k:
	if e != 195 {
		goto D
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	j = ag
E:
	if j != 74 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = s
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a1
	t = 4693454636600786944
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	ai = Fn10130(m, a+48, a+32)
	b = m.M
	if ai != 0 {
		goto c
	}
	goto a
l:
	if e != 195 {
		goto F
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	i = ad
G:
	if i != 74 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = q
	aY = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aZ
	r = 4693453537089159168
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = r
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	af = Fn10130(m, a+16, a)
	b = m.M
	if af == 0 {
		goto a
	}
	goto c
F:
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	i = ae
	goto G
D:
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	j = ah
	goto E
B:
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	k = ak
	goto C
z:
	an = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	l = an
	goto A
w:
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	n = aq
	goto x
y:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = y
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a7
	z = 4693366194634227712
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	ar = Fn10130(m, a+144, a+128)
	b = m.M
	if ar != 0 {
		goto c
	}
	goto a
s:
	at = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	o = at
	goto t
v:
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = C
	ba = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bb
	D = 4681728207651602432
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = C
	av = Fn10130(m, a+592, a+576)
	b = m.M
	if av != 0 {
		goto c
	}
	goto a
u:
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = A
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a9
	B = 4681729856919044096
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = A
	au = Fn10130(m, a+560, a+544)
	b = m.M
	if au != 0 {
		goto c
	}
	goto a
q:
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	p = ax
	goto r
g:
	bI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bJ
	Fn10157(m, a+704, a+256, 664568, 4989192)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bN
	Fn10157(m, a+704, a+240, 594632, 4989264)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Q
	Fn10157(m, a+704, a+224, 183536, 4989336)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	Fn10157(m, a+864, a+208, 111736, 4989408)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bR
	Fn9886(m, a+672, a+192, a+176)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if 1 < uint64(U+-1) {
		goto H
	}
	g = float64(0)
	V = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.F64_gt(V, g)|base.F64_lt(V, g) != 1 {
		goto a
	}
	h = g
	goto e
f:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bH
	aM = Fn10149(m, a+288, a+272)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM != -1 {
		goto a
	}
	goto g
H:
	if U == 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bT
	aT = Fn10003(m, a+160)
	b = m.M
	if aT != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn5720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, n, H, I, J, K, L, j, g, N, O, P int32
	var Q, R, S, T, U, V, W, X, e, o, Y, Z, aa, ab, ac, ad int32
	var p, d, ae, af, q, ag, ah, ai, aj, ak, al int32
	var c, r, s, t, u, am, k, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, h, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, v, w, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, x, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, y, z, a5, a6, a7, a8, a9, A, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, i, bj, bk, bl, bm, bn, B int64
	var f, l, C, bo, bp, bq, br float64
	D = m.G0
	b = D - 2864
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+800)) < 131073 {
		goto e
	}
	Fn8678(m, b+800)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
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
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	n = G + 8450
	H = Fn10113(m, n, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(H)
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = r + -1
	if 3 < uint64(s) {
		goto d
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto g
	}
	t = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(t) {
		goto h
	}
	u = t
i:
	k = u
f:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	an = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	Fn9927(m, b+768, 2, n, b+504, l1, b+488, b+472, 1, b+552)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	Fn9115(m, b+752, b+456)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	Fn10116(m, b+440)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	ax = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	K = Fn9956(m, b+424, b+408, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	g = j + l1
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	Fn9957(m, b+736, b+392)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	O = Fn9958(m, b+376)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto l
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	Fn9477(m, b+2848, b+360)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
l:
	v = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	Fn10157(m, b+704, b+344, 183536, 4843248)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	Fn10157(m, b+688, b+328, 97528, 4843320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	Fn10157(m, b+672, b+312, 139696, 4843392)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	U = Fn10129(m, b+296, 135696, 8)
	a = m.M
	if U == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	Fn10157(m, b+656, b+280, 183536, 4843464)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	Fn10157(m, b+640, b+264, 97528, 4843536)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	Fn10157(m, b+624, b+248, 607976, 4843608)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	l = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = l
	C = *(*float64)(unsafe.Add(a, uint32(b)+624))
	x = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if x != 1 {
		goto m
	}
	if e != 1 {
		goto b
	}
	if base.F64_eq(C, l) != 0 {
		goto c
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	aj = Fn9956(m, b+40, b+24, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto k
	}
j:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bl != 0 {
		goto n
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(br) == 0 {
		goto o
	}
n:
	Fn10117(m)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	Fn9116(m, b+2848, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
o:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2864
	return
a:
	return
d:
	k = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
g:
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
p:
	am = Fn9997(m, f)
	a = m.M
	k = am
	goto f
h:
	u = 9221120237041090560
	goto i
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	Fn10157(m, b+2848, b+168, 642312, 4843680)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn10157(m, b+608, b+152, 183536, 4843752)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	Fn10157(m, b+2848, b+136, 128032, 4843824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	bp = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))))
	p = 5
	Fn9120(m, b+592, p)
	a = m.M
	bq = *(*float64)(unsafe.Add(a, uint32(b)+592))
	d = j + base.I32_trunc_sat_f64_u(bq)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a9)
	ae = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(ae)
	af = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4693776999666155520
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693767447658889216
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	if q != 0 {
		goto q
	}
	ag = Fn10115(m, 643808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = base.F64_convert_i32_u(ag)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	Fn9394(m, b+2848, b+120, 2396184, b+104)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
r:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	Fn9870(m, b+2848, b+88, b+72, b+56)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
m:
	o = base.I32_wrap_i64(x)
	if o&-129 != 67 {
		goto s
	}
	if e&127 == 67 {
		goto t
	}
s:
	if o != e {
		goto b
	}
	if e != 4 {
		goto u
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	Y = Fn10146(m, b+232, b+216)
	a = m.M
	if Y == 0 {
		goto c
	}
	goto b
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	Z = Fn10130(m, b+200, b+184)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto c
u:
	if base.I32_trunc_sat_f64_u(C) == base.I32_trunc_sat_f64_u(l) {
		goto c
	}
	goto b
q:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto r
}
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, aj, ak, al, o, j, g, k, am, d, q int32
	var an, ao, ap, aq, ar, as, at, au, r, s, f, t, av, aw, h, l int32
	var ax, e, u, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS int32
	var c, aT, aU, aV, aW, v, aX, aY, aZ, a0, w, a1, a2, a3, a4, a5 int64
	var x, a6, a7, a8, a9, ba, bb, bc, bd, y, z, be, bf, bg, bh, bi int64
	var bj, bk, A, bl, bm, bn, bo, bp, bq, br, bs, bt, B, bu, bv, bw int64
	var bx, by, bz, bA, bB, C, D, E, F, bC, p, G, H, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, I, J, bL, bM, bN, bO, bP, bQ, K, L, bR int64
	var bS, bT, bU, bV, bW, N, bX, bY, bZ, b0, b1, b2, O, P, Q, R int64
	var b3, b4, b5, b6, S, b7, b8 int64
	var T, U, b9, ca, cb, V, W, cc, i, cd, X, Y, Z, aa, ab, ac float64
	var ad, n float64
	ae = m.G0
	b = ae - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+960)) < 131073 {
		goto i
	}
	Fn8678(m, b+960)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aU
	Fn10157(m, b+944, b+640, 455032, 5382456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aW
	Fn10157(m, b+928, b+624, 437744, 5382528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(v+-1) {
		goto q
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+928))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto j
	}
b:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	Fn10157(m, b+3008, b+80, 455032, 5385840)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn10157(m, b+3008, b+64, 149488, 5385912)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn5845(m, b+880, l1, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	Fn5846(m, b+3008, b+32, b+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(S+-1) {
		goto r
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto c
	}
d:
	n = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 3024
	return
a:
	return
f:
	Fn10017(m, 42, 243456)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = float64(1)
	goto e
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a0
	Fn10157(m, b+912, b+592, 222304, 5382600)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if al != 7 {
		goto k
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(b9) != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	j = o + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	ca = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	g = b + 736
	k = b + 480
	am = m.G0
	d = am - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if q == 6 {
		goto s
	}
	if q != 33 {
		goto t
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	Fn8721(m, d+32, d+16)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a5
	Fn8779(m, g, d)
	a = m.M
l:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(x+-1) {
		goto u
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+736))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto m
	}
	goto f
q:
	if v == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	aj = Fn10003(m, b+608)
	a = m.M
	if aj == 0 {
		goto b
	}
	goto j
k:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	Fn10157(m, b+3008, b+576, 455032, 5384472)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	Fn10157(m, b+880, b+560, 437744, 5384544)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	Fn10157(m, b+848, b+544, 222304, 5384616)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	Fn5838(m, b+656, b+528, b+512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(N+-1) {
		goto v
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto b
	}
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(cb))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ap)>>4) & 1)
	goto l
t:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto l
m:
	Fn9120(m, b+848, 4)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	Fn10157(m, b+832, b+448, 376, 5382672)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn9306(m, b+3008, b+432, b+416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = -2251799813685248
	y = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	Fn9895(m, b+896, b+400, b+384, b+368, 0, b+728)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn10157(m, b+864, b+352, 639584, 5382744)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	bi = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bk
	cc = *(*float64)(unsafe.Add(a, uint32(j)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cc
	r = 4
	Fn9120(m, b+800, r)
	a = m.M
	i = *(*float64)(unsafe.Add(a, uint32(b)+800))
	s = base.I32_trunc_sat_f64_u(i)
	f = o + s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 130270147
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694290609035280384
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694290265437896704
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4692559359257870336
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	if t != 0 {
		goto w
	}
	av = Fn10115(m, 703656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_u(av)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	bl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	Fn9394(m, b+3008, b+336, 2464152, b+320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
x:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	h = b + 696
	l = b + 304
	ax = m.G0
	e = ax - 48
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u == 6 {
		goto y
	}
	if u != 33 {
		goto z
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = br
	Fn8721(m, e+32, e+16)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bt
	Fn8779(m, h, e)
	a = m.M
n:
	m.G0 = e + 48
	B = *(*int64)(unsafe.Add(a, uint32(b)+704))
	if 1 < uint64(B+-1) {
		goto A
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+696))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto o
	}
	goto g
u:
	if x == 0 {
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	aq = Fn10003(m, b+464)
	a = m.M
	if aq == 0 {
		goto f
	}
	goto m
w:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_trunc_sat_f64_u(cd))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aA)>>4) & 1)
	goto n
z:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto n
o:
	Fn9120(m, b+784, 4)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	Fn10157(m, b+768, b+272, 376, 5382816)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	Fn9306(m, b+3008, b+256, b+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+808))
	D = C + -1
	if 3 < uint64(D) {
		goto h
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto B
	}
	E = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(E) {
		goto C
	}
	F = E
D:
	p = F
p:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn9895(m, b+752, b+224, b+208, b+192, 1, b+688)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	Fn9870(m, b+3008, b+176, b+160, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = I
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	bL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	Fn5835(m, b+3008, l1, b+128, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
A:
	if B == 0 {
		goto g
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	aB = Fn10003(m, b+288)
	a = m.M
	if aB == 0 {
		goto g
	}
	goto o
h:
	p = C<<43 | base.I64_extend_i32_u(s) | -2251799813685248
	goto p
B:
	if base.F64_ge(i, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto h
	}
E:
	bC = Fn9997(m, i)
	a = m.M
	p = bC
	goto p
C:
	F = 9221120237041090560
	goto D
v:
	ab = float64(1)
	if N == 0 {
		n = ab
		goto e
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	aL = Fn10003(m, b+496)
	a = m.M
	if aL == 0 {
		n = ab
		goto e
	}
	goto b
r:
	if S == 0 {
		goto d
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	aQ = Fn10003(m, b)
	a = m.M
	if aQ != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn7458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, al, d, h, c, am, an, ao, i, ap, aq int32
	var ar, j, as, at, au, k, av, aw, l, ax, ay, az, n, aA, aB, aC int32
	var o, aD, aE, aF, p, aG, aH, aI, q, aJ, aK, aL, r, aM, aN, aO int32
	var s, aP, aQ, aR, aS, aT, aU, aV, aW, t, aX, aY, aZ, a0 int32
	var e, u, a1, a2, v, w, a3, a4, a5, a6, x, a7, a8, y, z, a9 int64
	var ba, A, B, bb, bc, C, D, bd, be, E, F, bf, bg, G, H, bh int64
	var bi, I, J, bj, bk, K, L, bl, bm, N, O, bn, bo, P, Q, bp int64
	var bq, R, br, bs, S, bt, bu, bv, T, U, bw, bx, V, by, bz, W int64
	var X, bA, bB, Y, Z, aa, bC, f, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, ab, ac, bR, bS int64
	var ad, ae, bT, bU, bV, g, af, bW float64
	ag = m.G0
	b = ag - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+1008)) < 131073 {
		goto f
	}
	Fn8678(m, b+1008)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(u+-1) {
		goto g
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto e
	}
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a6
	Fn10157(m, b+992, b+640, 97528, 2660640)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+992))
	c = h + base.I32_trunc_sat_f64_u(bT)
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	switch am + -10 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
	case 9:
		goto q
	case 11:
		goto r
	}
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto s
	}
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 3056
	return
d:
	return
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto t
	}
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if u == 0 {
		goto e
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	aj = Fn10003(m, b+656)
	a = m.M
	if aj != 0 {
		goto h
	}
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(Z == 0) == 0 {
		goto u
	}
	g = float64(1)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = g
	af = float64(0)
	if base.F64_gt(g, af)|base.F64_lt(g, af) != 0 {
		goto w
	}
	t = h + l1
	bW = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bW
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	bC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	Fn10157(m, b+944, b+160, 6328, 2660784)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	Fn9876(m, b+720, b+144, b+128, b+112, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bK
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto x
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
y:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	bA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	Y = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	aW = Fn10130(m, b+256, b+240)
	a = m.M
	if aW == 0 {
		goto a
	}
	goto b
z:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	by = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	W = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	aV = Fn10130(m, b+288, b+272)
	a = m.M
	if aV != 0 {
		goto b
	}
	goto a
A:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	R = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	aQ = Fn10130(m, b+400, b+384)
	a = m.M
	if aQ == 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	Fn10157(m, b+720, b+368, 98312, 2660712)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bU
	S = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	bt = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	aS = Fn10129(m, b+352, 105496, 7)
	a = m.M
	if aS != 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	aT = Fn10129(m, b+336, 102208, 10)
	a = m.M
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aU == 0 {
		goto B
	}
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	Fn10004(m, l0, b+320, b+304)
	a = m.M
	goto c
q:
	if d != 195 {
		goto C
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = aN
D:
	if s != 84 {
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	P = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	aP = Fn10130(m, b+624, b+608)
	a = m.M
	if aP == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto E
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = aK
F:
	if r != 84 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	bl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bm
	N = 4681734804721369088
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	aM = Fn10130(m, b+592, b+576)
	a = m.M
	if aM == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto G
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = aH
H:
	if q != 84 {
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	bj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	K = 4681754595930669056
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	aJ = Fn10130(m, b+560, b+544)
	a = m.M
	if aJ == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto I
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = aE
J:
	if p != 84 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	bh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	I = 4681752946663227392
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	aG = Fn10130(m, b+528, b+512)
	a = m.M
	if aG == 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto K
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aB
L:
	if o != 79 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	G = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	aD = Fn10130(m, b+496, b+480)
	a = m.M
	if aD == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto M
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = ay
N:
	if n != 65 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	bd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = be
	E = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	aA = Fn10130(m, b+464, b+448)
	a = m.M
	if aA == 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto O
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = av
P:
	if l != 65 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	bb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	C = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	ax = Fn10130(m, b+432, b+416)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto Q
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = at
R:
	switch k&65535 + -80 {
	case 0:
		goto A
	default:
		goto a
	case 2:
		goto y
	case 6:
		goto z
	}
o:
	if d != 195 {
		goto S
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = aq
T:
	if j != 77 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	A = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	as = Fn10130(m, b+224, b+208)
	a = m.M
	if as == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto U
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = an
V:
	if i != 73 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	y = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	ap = Fn10130(m, b+192, b+176)
	a = m.M
	if ap == 0 {
		goto a
	}
	goto b
U:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = ao
	goto V
S:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = ar
	goto T
Q:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = au
	goto R
O:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aw
	goto P
M:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = az
	goto N
K:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = aC
	goto L
I:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aF
	goto J
G:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aI
	goto H
E:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = aL
	goto F
C:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = aO
	goto D
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
u:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(Z == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bV) == 0))
	goto v
x:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn7601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var ao, a, ap, aq, ar, as, at, au, n, o, h, av, aw, ax, p, ay int32
	var az, q, aA, aB, aC, aD, aE, aF, r, aG, aH, aI, aJ, s, aK, t int32
	var u, aL, aM, v, aN, w, x, aO, aP, y, aQ, z, A, aR int32
	var c, B, aS, aT, C, D, aU, aV, E, F, aW, aX, G, H, aY, aZ int64
	var I, d, J, K, a0, L, a1, N, O, P, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, Q, R, bb, bc, i, bd, S, T, be, bf, bg, bh, bi int64
	var bj, bk, bl, U, V, bm, bn, W, X, Y, bo, bp, bq, br, bs, bt int64
	var bu, bv, Z, aa, bw, bx, ab, by, bz, bA, bB, ac, ad, ae, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, af, bU, e, ag, j, ah, bV, f, ai, k, aj, bW float64
	var g, ak, l, al, am, an float64
	ao = m.G0
	a = ao - 2976
	m.G0 = a
	if 33030144 <= uint32(a+928) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ap-(a+928)) < 131073 {
		goto d
	}
	Fn8678(m, a+928)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	aS = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	Fn9878(m, a+912, a+560, a+544)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = C
	D = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = D
	aU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = C
	Fn9878(m, a+896, a+528, a+512)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = E
	F = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = F
	aW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = E
	Fn9878(m, a+880, a+496, a+480)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = H
	aY = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	aZ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = H
	Fn8774(m, a+704, a+464, a+448)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+704))
	if base.F64_eq(bQ, float64(0)) != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	bR = *(*float64)(unsafe.Add(b, uint32(l5)))
	o = base.I32_trunc_sat_f64_u(bR)
	h = n + o
	av = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(av) < 2 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if 1 < uint32(aw) {
		goto g
	}
f:
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = I
b:
	K = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = K
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a0
	if base.I32_wrap_i64(K) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(o)
	L = 72
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = L
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a1
	Fn9424(m, a+816, a+320, 1)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	N = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = N
i:
	i = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i
	bd = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bd
	if base.I32_wrap_i64(i) != 4 {
		goto j
	}
	S = 4632233691727265792
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = S
	T = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = T
	be = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = T
	Fn9070(m, a+704, 3, a+288, a+272)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bh
k:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bl
	Fn9419(m, a+864, a+256)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+864))
	if base.F64_ne(af, float64(0)) != 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aH == 0 {
		goto m
	}
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = U
	V = 4629137466983448576
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	bm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bn
	Fn10004(m, l0, a+16, a)
	b = m.M
c:
	m.G0 = a + 2976
	return
a:
	return
e:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(l1)
	az = *(*int32)(unsafe.Add(b, _consts[0]))
	q = az + l1
	P = int64(*(*uint8)(unsafe.Add(b, uint32(q)+16)))
	bS = *(*float64)(unsafe.Add(b, uint32(q)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = P
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a2
	Fn10157(m, a+800, a+432, 581512, 4495128)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a4
	Fn10157(m, a+784, a+416, 581608, 4495200)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ba
	Fn9870(m, a+768, a+400, a+384, a+368)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Q
	R = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = Q
	bb = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bc
	Fn9878(m, a+848, a+352, a+336)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
g:
	ax = *(*int32)(unsafe.Add(b, uint32(h)+4))
	d = *(*int64)(unsafe.Add(b, uint32(n+ax)+8))
	if d == 0 {
		J = 0
		*(*int64)(unsafe.Add(b, uint32(a)+712)) = J
		*(*int64)(unsafe.Add(b, uint32(a)+704)) = J
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(b, uint32(a)+712)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+704)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		p = a + 704
		*(*int64)(unsafe.Add(b, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
j:
	if i == 1 {
		r = a + 864
		goto n
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bj
	Fn9067(m, a+704, a+304)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	r = a + 704
n:
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	bT = *(*float64)(unsafe.Add(b, uint32(r)))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_div(bT, float64(50))
	goto k
l:
	W = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if base.I32_wrap_i64(W) != 4 {
		goto o
	}
	X = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = X
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Y
	bo = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Y
	Fn9070(m, a+704, 3, a+224, a+208)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = br
p:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bv
	Fn9419(m, a+704, a+192)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+704))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if base.I32_wrap_i64(Z) != 4 {
		goto s
	}
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aa
	bw = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bx
	ab = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aa
	Fn9070(m, a+832, 3, a+160, a+144)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
t:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bB
	Fn9419(m, a+704, a+128)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+704))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
v:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if base.I32_wrap_i64(ac) != 4 {
		goto w
	}
	ad = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ad
	ae = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ae
	bC = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ae
	Fn9070(m, a+704, 3, a+96, a+80)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bF
x:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bJ
	Fn9419(m, a+704, a+64)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+704))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
z:
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	am = base.F64_add(base.F64_convert_i32_s(x<<1|u<<2|A), float64(30))
	if base.F64_eq(af, float64(2)) != 0 {
		goto A
	}
	an = am
B:
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = an
	aR = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aR == 0 {
		goto C
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bN
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto c
m:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4629137466983448576
	goto c
o:
	if W == 1 {
		s = a + 880
		goto D
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bt
	Fn9067(m, a+704, a+240)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = a + 704
D:
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	bU = *(*float64)(unsafe.Add(b, uint32(s)))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_div(bU, float64(255))
	goto p
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		t = 0
		goto E
	}
	ag = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ag)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto F
	}
	ah = j
G:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
E:
	u = t
	goto r
F:
	ah = base.F64_add(j, ag)
	goto G
s:
	if Z == 1 {
		v = a + 896
		goto H
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	Fn9067(m, a+704, a+176)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	v = a + 704
H:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	bV = *(*float64)(unsafe.Add(b, uint32(v)))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_div(bV, float64(255))
	goto t
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		w = 0
		goto I
	}
	ai = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ai)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto J
	}
	aj = k
K:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
I:
	x = w
	goto v
J:
	aj = base.F64_add(k, ai)
	goto K
w:
	if ac == 1 {
		y = a + 912
		goto L
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bH
	Fn9067(m, a+704, a+112)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	y = a + 704
L:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	bW = *(*float64)(unsafe.Add(b, uint32(y)))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_div(bW, float64(255))
	goto x
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		z = 0
		goto M
	}
	ak = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ak)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto N
	}
	al = l
O:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
M:
	A = z
	goto z
N:
	al = base.F64_add(l, ak)
	goto O
A:
	an = base.F64_add(am, float64(60))
	goto B
C:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bP
	goto c
}
func Fn7623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, ax, ay, B, c, g, az, h, r, aA, C, D, E, aB, aC int32
	var F, i, aD, j, s, aE, G, H, I, aF, aG, aH, J, K, L, N int32
	var O, P, Q, aI, aJ, aK, R, k, aL, l, t, aM, S, T, U, aN int32
	var aO, aP, V, n, aQ, o, u, aR, W, X, Y, aS, aT, aU, Z, p int32
	var aV, q, v, aW, aa, ab, ac, aX, aY, aZ, a0, a1, e int32
	var d, a2, a3, a4, a5, w, a6, a7, a8, a9, ba, bb, bc, x, bd, ad int64
	var ae, be, bf, bg, bh, bi, bj, y, bk, bl, bm, bn, bo, bp, bq, af int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, ag, ah, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, ai, aj, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, ak, al, bX, bY, bZ, b0, b1, b2, am, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, an, ao, ch, ci, cj, f, ap, z, aq, A, ar, ck, cl, as float64
	var at, cm, cn, co, cp, cq, cr, au, av float64
	aw = m.G0
	b = aw - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto n
	}
	g = B
o:
	if g == 0 {
		h = B
		goto p
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = az
p:
	if h == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[56])))
	if int32(uint32(r)>>16) != h {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + aA
	D = r & 65535
	E = D << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	cg = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cg
q:
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	if 1 < uint64(w+-1) {
		goto r
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	N = c + l1
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(N)+656)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	ck = *(*float64)(unsafe.Add(a, uint32(N)+648))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ck
s:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	P = base.I32_wrap_i64(y)
	if P == 0 {
		goto t
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	Q = 304
	Fn9166(m, b+544, b+Q, Q, b+288, 3012576, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if P != 9 {
		goto u
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	Fn8778(m, b+416, b+192)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(af+-1) {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+416))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto g
	}
h:
	Z = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT == 7 {
		goto w
	}
	p = Z
x:
	if p == 0 {
		q = Z
		goto y
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aV
y:
	if q == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[57])))
	if int32(uint32(v)>>16) != q {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aa = c + aW
	ab = v & 65535
	ac = ab << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	cr = *(*float64)(unsafe.Add(a, uint32(aa+ac+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cr
z:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = al
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	Fn8800(m, b+448, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
A:
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
B:
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(am+-1) {
		goto C
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+544))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto j
	}
	e = l3
b:
	cd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	m.G0 = b + 2624
	return
a:
	return
n:
	g = base.I32_trunc_sat_f64_u(cf)
	goto o
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	Fn9162(m, b+448, b+400, 261352, 3012432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto q
D:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	O = c + l1
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(O)+672)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	cl = *(*float64)(unsafe.Add(a, uint32(O)+664))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cl
	goto s
c:
	F = 0
	ch = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto E
	}
	i = F
F:
	if i == 0 {
		j = F
		goto G
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aD
G:
	if j == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[58])))
	if int32(uint32(s)>>16) != j {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + aE
	H = s & 65535
	I = H << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	ci = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ci
H:
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	if base.I32_wrap_i64(x) != 4 {
		goto I
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	ae = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	Fn9070(m, b+528, 6, b+336, b+320)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+528))
	A = cj
J:
	ar = float64(0)
	if base.F64_gt(A, ar)|base.F64_lt(A, ar) != 0 {
		goto D
	}
	goto f
r:
	if w == 0 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	aC = Fn10003(m, b+384)
	a = m.M
	if aC != 0 {
		goto f
	}
	goto c
E:
	i = base.I32_trunc_sat_f64_u(ch)
	goto F
k:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	Fn9162(m, b+448, b+368, 244056, 3012504)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto H
I:
	if x == 1 {
		J = l0
		goto K
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn9067(m, b+448, b+352)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	J = b + 448
K:
	f = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
M:
	A = base.F64_convert_i32_u(L & 8192)
	goto J
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		K = 0
		goto N
	}
	ap = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ap)), f)
	if base.F64_lt(z, float64(0)) != 0 {
		goto O
	}
	aq = z
P:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
N:
	L = K
	goto M
O:
	aq = base.F64_add(z, ap)
	goto P
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	Fn10157(m, b+480, b+272, 97168, 6198792)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	V = 0
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 7 {
		goto Q
	}
	n = V
R:
	if n == 0 {
		o = V
		goto S
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aQ
S:
	if o == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[59])))
	if int32(uint32(u)>>16) != o {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	W = c + aR
	X = u & 65535
	Y = X << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	cp = *(*float64)(unsafe.Add(a, uint32(W+Y+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cp
T:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	bN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bP
	Fn9870(m, b+448, b+240, b+224, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	goto B
g:
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn10157(m, b+512, b+160, 97168, 3012648)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto U
	}
	k = R
V:
	if k == 0 {
		l = R
		goto W
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aL
W:
	if l == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[60])))
	if int32(uint32(t)>>16) != l {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	S = c + aM
	T = t & 65535
	U = T << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = by
	cn = *(*float64)(unsafe.Add(a, uint32(S+U+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cn
X:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ah
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	Fn9870(m, b+448, b+128, b+112, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto A
v:
	if af == 0 {
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	aJ = Fn10003(m, b+176)
	a = m.M
	if aJ == 0 {
		goto h
	}
	goto g
U:
	k = base.I32_trunc_sat_f64_u(cm)
	goto V
m:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn9162(m, b+448, b+144, 45304, 3012720)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto X
Q:
	n = base.I32_trunc_sat_f64_u(co)
	goto R
l:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	Fn9162(m, b+448, b+256, 45304, 6198864)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto T
w:
	p = base.I32_trunc_sat_f64_u(cq)
	goto x
i:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	Fn9162(m, b+448, b+80, 45304, 3012792)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto z
j:
	if y&4294967295 != 9 {
		goto Y
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn9604(m, b+448, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b8
	e = b + 528
	goto b
C:
	if am == 0 {
		e = l3
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	aZ = Fn10003(m, b+32)
	a = m.M
	if aZ == 0 {
		e = l3
		goto b
	}
	goto j
Y:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	Fn10157(m, b+448, b+16, 304, 3012864)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cc
	e = b + 528
	goto b
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, f, d, ax, e, c, r, ay, s, g, az, t int32
	var aA, aB, aC, aD, aE, aF, aG, u, v, aH, w, x, aI, y, z, aJ int32
	var A, B, aK, C, D, aL, E, F, aM, G, H, aN, I, J, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var h, K, aZ, a0, a1, L, N, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, O, bd, be, bf, P, i, bg, Q, R, j, bh, S, T, k int64
	var bi, U, V, l, bj, W, X, n, bk, Y, Z, o, bl, aa, ab, p int64
	var bm, ac, ad, q, bn, ae, af, bo, ag, ah, ai, aj, bp, bq, ak, al int64
	var am, br, bs, bt, an, ao, ap, bu, bv, aq, ar, as int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL float64
	var bM, bN, bO float64
	_ = aw
	at = m.G0
	b = at - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+864)) < 131073 {
		goto b
	}
	Fn8678(m, b+864)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	aw = 0
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	d = Fn10114(m, l1, 12)
	a = m.M
	ax = Fn10113(m, f+4565, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + e
	r = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ax)
	Fn10056(m, d)
	a = m.M
	ay = Fn10113(m, f+4569, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(ay)
	Fn10056(m, d)
	a = m.M
	s = 2
	Fn9120(m, b+832, s)
	a = m.M
	bw = *(*float64)(unsafe.Add(a, uint32(b)+832))
	g = e + base.I32_trunc_sat_f64_u(bw)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(az)
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	if t != 0 {
		goto c
	}
	aA = Fn10115(m, 516984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aA)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	Fn9394(m, b+848, b+544, 2313744, b+528)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	N = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = N
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	Fn9304(m, b+848, b+512, b+496, b+480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a6
	bx = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bx
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD == 0 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	Fn9166(m, b+752, b+464, 6328, b+448, 4428024, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bc
	aF = Fn10113(m, f+4573, d)
	a = m.M
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aF)
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	Fn9166(m, b+848, b+432, 517632, b+416, 4429176, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(u)
	v = e + u
	P = int64(*(*uint8)(unsafe.Add(a, uint32(v)+3520)))
	by = *(*float64)(unsafe.Add(a, uint32(v)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bg
	Fn9881(m, b+752, b+400, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = bz
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(w)
	x = e + w
	R = int64(*(*uint8)(unsafe.Add(a, uint32(x)+3008)))
	bA = *(*float64)(unsafe.Add(a, uint32(x)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = R
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	Fn9881(m, b+752, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+752))
	S = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bB
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(y)
	z = e + y
	T = int64(*(*uint8)(unsafe.Add(a, uint32(z)+3344)))
	bC = *(*float64)(unsafe.Add(a, uint32(z)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = T
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	Fn9881(m, b+752, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+752))
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bD
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(A)
	B = e + A
	V = int64(*(*uint8)(unsafe.Add(a, uint32(B)+3536)))
	bE = *(*float64)(unsafe.Add(a, uint32(B)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	bj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	Fn9881(m, b+752, b+304, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+752))
	W = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bF
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(C)
	D = e + C
	X = int64(*(*uint8)(unsafe.Add(a, uint32(D)+3552)))
	bG = *(*float64)(unsafe.Add(a, uint32(D)+3544))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = X
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	Fn9881(m, b+752, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bH
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(E)
	F = e + E
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(F)+3408)))
	bI = *(*float64)(unsafe.Add(a, uint32(F)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	bl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	Fn9881(m, b+752, b+240, b+224)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bJ
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(G)
	H = e + G
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(H)+3328)))
	bK = *(*float64)(unsafe.Add(a, uint32(H)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	bm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	Fn9881(m, b+752, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bL
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(I)
	J = e + I
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(J)+3376)))
	bM = *(*float64)(unsafe.Add(a, uint32(J)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	bn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	Fn9881(m, b+752, b+176, b+160)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bN
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	aP = Fn10115(m, 517768)
	a = m.M
	aQ = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(aP)
	Fn10056(m, d)
	a = m.M
	aR = Fn10113(m, f+4575, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aR)
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn10157(m, b+752, b+144, 376, 4430112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	ai = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	bp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9136(m, b+752, b+128, b+112, b+96, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn10113(m, f+4576, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aU)
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	al = 4692639486167744512
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = al
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	Fn9430(m, b+752, b+80, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(an)
	bO = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bO
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	ao = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ap
	bu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9303(m, b+752, b+32, b+16, 132808088)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9552(m, b+752, b)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		as = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
		*(*int64)(unsafe.Add(a, uint32(l0))) = as
		m.G0 = b + 2912
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(t)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, i, as, br, bs, bt, Y, A, at, au, bu, bv, bw, bx, Z int64
	var l, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, av, aw, bK int64
	var bL, bM, e, bN, bO, bP, bQ, J, u, ax, ay, az, aA, bR, aa, n int64
	var aB, bS, bT, bU, bV, o, p, aC, bW, bX, bY, aD, bZ, b0, b1, b2 int64
	var b3, b4, aE, aF, aG, b5, b6, aH, b7, b8, b9, ca, K, cb, cc, cd int64
	var ce, aI, cf, cg, aJ, ch, aK, ci int64
	var cj, b, d, B, h, ck, cl, cm, aL, aM, q, cn, co, cp, cq, cr int32
	var aN, cs, C, ab, ct, cu, cv, ac, aO, aP, cw, aQ, L, cx, N, O int32
	var aR, D, aS, aT, E, ad, cy, ae, af, cz, aU, aV, cA, aW, cB, aX int32
	var aY, cC, aZ, a0, a1, cD, a2, P, cE, Q, R, a3, F, a4, a5, G int32
	var ag, cF, ah, ai, cG, a6, a7, cH, cI, cJ, cK, cL, cM, cN, a8, a9 int32
	var ba, r, cO, bb, v, cP, cQ, cR, bc, cS, bd, be, w, cT, cU, cV int32
	var bf, cW, cX, cY, aj, cZ, bg, bh, ak, x, bi, bj, c0, c, H, bk int32
	var c1, c2, bl, c3 int32
	var c4, c5, y, c6, S, al, am, an, c7, T, c8, U, j, c9, V, da float64
	var W, k, db, g, ao, bm, ap, dc, f, X, aq, dd, z, ar, bn, de float64
	var bo, bp, df, I, bq, dg float64
	s = 0
	cj = m.G0
	b = cj - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = base.I32_trunc_sat_f64_u(c4)
	h = d + B
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ck) < 4 {
		y = float64(0)
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(cl) < 4 {
		y = float64(0)
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+cm)+24))
	if t == 0 {
		y = float64(0)
		goto c
	}
	if 18444492273895866367 < uint64(t) {
		goto F
	}
	y = base.F64_reinterpret_i64(t)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	aM = base.I32_trunc_sat_f64_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aM)
	q = d + aM
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
G:
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(co) < 6 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(cp) < 6 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+cq)+40))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto H
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	Fn9207(m, b+592, b+352)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
o:
	av = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	bK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn9290(m, b+592, b+256, b+240)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
I:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	db = *(*float64)(unsafe.Add(a, uint32(b)+592))
	e = bM
	g = db
b:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	if uint64(e+-1) <= 1 {
		ao = g
		goto p
	}
	if e == 0 {
		goto f
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	cK = Fn10003(m, b+224)
	a = m.M
	if cK == 0 {
		goto f
	}
J:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	Fn10112(m, B, 5, b+208)
	a = m.M
K:
	ap = float64(0)
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(cL) < 5 {
		f = ap
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(cM) < 5 {
		f = ap
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+cN)+32))
	if u == 0 {
		f = ap
		goto d
	}
	if 18444492273895866367 < uint64(u) {
		goto L
	}
	f = base.F64_reinterpret_i64(u)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto q
	}
	r = base.I32_trunc_sat_f64_s(f)
M:
	X = base.F64_convert_i32_s(r)
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.F64_ge(X, base.F64_convert_i32_u(cO)) == 0 {
		goto N
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	ay = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	Fn10112(m, B, 0, b+192)
	a = m.M
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
O:
	m.G0 = b + 608
	return
F:
	if t&4398046511104 != 0 {
		aL = b + 592
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		c5 = *(*float64)(unsafe.Add(a, uint32(b)+592))
		y = c5
		goto c
	}
	y = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto c
P:
	Fn10017(m, 42, 60800)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto O
p:
	bm = float64(0)
	if base.F64_gt(ao, bm)|base.F64_lt(ao, bm) == 1 {
		goto J
	}
	goto f
r:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	Fn9207(m, b+592, b+336)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	C = base.I32_wrap_i64(au)
	if 80 < C {
		goto Q
	}
	if C == 67 {
		goto s
	}
	if C != 72 {
		goto o
	}
	an = float64(0)
	Z = 0
	ab = d + base.I32_trunc_sat_f64_u(am)
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ct) < 3 {
		e = Z
		g = an
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(cu) < 3 {
		e = Z
		g = an
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+cv)+16))
	if l == 0 {
		e = Z
		g = an
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto R
	}
	e = 1
	g = base.F64_reinterpret_i64(l)
	goto b
t:
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto K
	}
	am = al
	au = at
	goto r
u:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	if base.I32_wrap_i64(A) != 0 {
		am = S
		au = A
		goto r
	}
	al = S
	at = A
	goto t
S:
	S = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	A = int64(uint64(i)>>43) & 255
	goto u
i:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	al = float64(0)
	at = Y
	goto t
H:
	if i&4398046511104 == 0 {
		goto S
	}
	aN = b + 592
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	S = c6
	A = bt
	goto u
a:
	return
T:
	aZ = d + base.I32_trunc_sat_f64_u(am)
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != -1 {
		a7 = a0
		goto U
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	a1 = b + 320
	V = float64(0)
	cD = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	da = *(*float64)(unsafe.Add(a, uint32(a1)))
	P = a2 + base.I32_trunc_sat_f64_u(da)
	cE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(a2+(cE-Q)+-4)))
	if R < cD {
		k = V
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if -1 < a3 {
		ai = a3
		goto v
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	F = base.I32_wrap_i64(bJ)
	if 83 <= F {
		goto V
	}
	G = 1
j:
	ag = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if -1 < ag {
		goto W
	}
	if R < Q {
		k = V
		goto g
	}
	W = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(G)))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ah = base.I32_trunc_sat_f64_s(W)
X:
	if ah < 0 {
		k = V
		goto g
	}
	ai = ah
v:
	k = base.F64_convert_i32_u(ai)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto x
	}
	a6 = base.I32_trunc_sat_f64_s(k)
Y:
	a7 = a6
U:
	if uint32(a7) < 3 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d+cH)+6)))
	ao = base.F64_convert_i32_u(cI)
	goto p
Z:
	if by != 195 {
		goto aa
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ac+6))))
	e = 195
	g = base.F64_convert_i32_u(cB<<3 + 704)
	goto b
R:
	if l&4398046511104 == 0 {
		goto ab
	}
	aW = b + 592
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	goto I
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4611686018427387904
	by = int64(*(*uint32)(unsafe.Add(a, uint32(b)+520)))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ac = d + base.I32_trunc_sat_f64_u(c7)
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aO != -1 {
		aV = aO
		goto ac
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	aP = b + 304
	T = float64(0)
	cw = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*float64)(unsafe.Add(a, uint32(aP)))
	L = aQ + base.I32_trunc_sat_f64_u(c8)
	cx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = *(*int32)(unsafe.Add(a, uint32(aQ+(cx-N)+-4)))
	if O < cw {
		j = T
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if -1 < aR {
		af = aR
		goto y
	}
	bB = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	D = base.I32_wrap_i64(bB)
	if 83 <= D {
		goto ad
	}
	E = 1
k:
	ad = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if -1 < ad {
		goto ae
	}
	if O < N {
		j = T
		goto h
	}
	U = base.F64_floor(base.F64_div(base.F64_convert_i32_s(O-N), base.F64_convert_i32_u(E)))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto z
	}
	ae = base.I32_trunc_sat_f64_s(U)
af:
	if ae < 0 {
		j = T
		goto h
	}
	af = ae
y:
	j = base.F64_convert_i32_u(af)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	aU = base.I32_trunc_sat_f64_s(j)
ag:
	aV = aU
ac:
	if 2 < aV {
		goto Z
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9290(m, b+576, b+288, b+272)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = bG
	g = c9
	goto b
Q:
	if C == 81 {
		goto T
	}
	if C != 195 {
		goto o
	}
	goto s
ad:
	if !(85 <= uint32(D)) {
		E = 2
		goto k
	}
	if !(87 <= uint32(D)) {
		E = 4
		goto k
	}
	if D == 90 {
		goto ah
	}
	aS = 8
ai:
	if D == 89 {
		goto aj
	}
	aT = aS
ak:
	E = aT
	goto k
ah:
	aS = 4
	goto ai
aj:
	aT = 2
	goto ak
z:
	cy = Fn10005(m, U)
	a = m.M
	ae = cy
	goto af
ae:
	if ad*E+N <= O {
		af = ad
		goto y
	}
	j = T
	goto h
A:
	cz = Fn10005(m, j)
	a = m.M
	aU = cz
	goto ag
ab:
	e = int64(uint64(l)>>43) & 255
	g = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto b
aa:
	aX = Fn10049(m, cn, 67)
	a = m.M
	aY = d + aX
	*(*int32)(unsafe.Add(a, uint32(aY))) = 1
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ac+8))))
	*(*uint16)(unsafe.Add(a, uint32(aY)+4)) = uint16(cC)
	e = 67
	g = base.F64_convert_i32_u(aX)
	goto b
V:
	if !(85 <= uint32(F)) {
		G = 2
		goto j
	}
	if !(87 <= uint32(F)) {
		G = 4
		goto j
	}
	if F == 90 {
		goto al
	}
	a4 = 8
am:
	if F == 89 {
		goto an
	}
	a5 = a4
ao:
	G = a5
	goto j
al:
	a4 = 4
	goto am
an:
	a5 = 2
	goto ao
w:
	cF = Fn10005(m, W)
	a = m.M
	ah = cF
	goto X
W:
	if ag*G+Q <= R {
		ai = ag
		goto v
	}
	k = V
	goto g
x:
	cG = Fn10005(m, k)
	a = m.M
	a6 = cG
	goto Y
L:
	if u&4398046511104 != 0 {
		a8 = b + 592
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		dc = *(*float64)(unsafe.Add(a, uint32(b)+592))
		f = dc
		goto d
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto d
q:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ap
	}
	a9 = 2147483647
aq:
	if base.F64_ne(f, f) != 0 {
		goto ar
	}
	ba = a9
as:
	r = ba
	goto M
ap:
	a9 = -2147483648
	goto aq
ar:
	ba = 0
	goto as
N:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(r + 2)
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	bR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	Fn10112(m, B, 4, b+176)
	a = m.M
	if -1 < r {
		v = r
		goto at
	}
	if base.F64_gt(X, float64(0)) != 0 {
		goto au
	}
	bb = 0
av:
	v = bb
at:
	if 2147483646 < uint32(v) {
		goto B
	}
	if base.F64_ne(X, base.F64_convert_i32_u(v)) != 0 {
		goto B
	}
	aq = float64(0)
	aa = 0
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cP) <= uint32(v) {
		z = aq
		o = aa
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cQ) <= uint32(v) {
		z = aq
		o = aa
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cR+v<<3)))
	if n == 0 {
		z = aq
		o = aa
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto aw
	}
	z = base.F64_reinterpret_i64(n)
	o = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	if base.I32_wrap_i64(o) != 6 {
		goto ax
	}
	bd = r + 1
	ar = base.F64_convert_i32_s(bd)
	if -2 < r {
		w = bd
		goto ay
	}
	if base.F64_gt(ar, float64(0)) != 0 {
		goto az
	}
	be = 0
aA:
	w = be
ay:
	if 2147483646 < uint32(w) {
		goto C
	}
	if base.F64_ne(ar, base.F64_convert_i32_u(w)) != 0 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cT) <= uint32(w) {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cU) <= uint32(w) {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+cV+w<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
m:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
aC:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	Fn9881(m, b+592, b+96, b+80)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bn
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	aj = base.I32_wrap_i64(aE)
	if aj&-129 == 67 {
		goto n
	}
	if aj < 6 {
		goto n
	}
	if base.B2i32(aj == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bn) == 0) != 0 {
		goto n
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	aH = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn9303(m, b+592, b+64, b+48, 1083501751)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	bg = b + 560
	bh = 32
	ak = b + bh
	x = b + 16
	bi = 1
	bj = 0
	c0 = m.G0
	c = c0 - 128
	m.G0 = c
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = K
	H = Fn10106(m, bj, 6)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cc
	Fn10112(m, H, bj, c+64)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ce
	Fn10112(m, H, bi, c+48)
	a = m.M
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aI
	Fn10112(m, H, 2, c+bh)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if bk != 54 {
		goto aD
	}
	de = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.I32_trunc_sat_f64_u(de) == 89768 {
		goto aE
	}
	bo = float64(0)
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if c1 == 6 {
		goto aG
	}
	bp = float64(0)
aH:
	I = bp
aI:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bl = base.I32_trunc_sat_f64_s(I)
aJ:
	if bl&1 != 0 {
		goto aK
	}
	bq = base.F64_convert_i32_s(bi)
aL:
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = bq
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	ch = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = ch
	Fn10112(m, H, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_convert_i32_u(H)
	m.G0 = c + 128
	dg = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dg))
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	ci = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	Fn10112(m, B, 5, b)
	a = m.M
	goto G
au:
	bb = -1
	goto av
E:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+592))
	z = dd
	o = bV
	goto e
B:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = X
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	bU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	Fn9290(m, b+592, b+160, b+144)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto E
aw:
	if n&4398046511104 != 0 {
		bc = b + 592
		*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto E
	}
	z = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	o = int64(uint64(n)>>43) & 255
	goto e
l:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	goto m
ax:
	Fn10017(m, 42, 68856)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	be = -1
	goto aA
C:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ar
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	bY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	Fn9290(m, b+464, b+128, b+112)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aC
aB:
	if p&4398046511104 != 0 {
		bf = b + 592
		*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
n:
	goto P
aD:
	cf = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cg
	Fn9024(m, c+80, bk, c+16)
	a = m.M
	df = *(*float64)(unsafe.Add(a, uint32(c)+80))
	I = df
	goto aI
aE:
	bo = float64(1)
	goto aF
aG:
	bp = bo
	goto aH
D:
	c2 = Fn10005(m, I)
	a = m.M
	bl = c2
	goto aJ
aK:
	bq = float64(4)
	goto aL
}
func Fn9578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cZ, c0, b, c, l, bC, c1, ag, ah, J, bD, bE, K, aL, bF, bG int32
	var aM, bH, bI, bJ, g, aN, ai, aO, bK, bL, aP, aQ, aR, L, bM, c2 int32
	var aj, ak, N, bN, bO, O, aS, bP, bQ, aT, bR, bS, bT, n, aU, bU int32
	var c3, o, P, c4, c5, c6, aV, c7, al, aW, p, c8, c9, da, db, dc int32
	var aX, dd, de, df, dg, bV, am, aY, q, dh, di, dj, dk, dl, r, Q int32
	var dm, dn, do, aZ, dp, an, a0, s, dq, dr, ds, dt, du, a1, dv, dw int32
	var dx, dy, ao, bW, bX, a2, bY, bZ, b0, b1, b2, b3, b4, t, R, h int32
	var S, dz, b5, b6, d, dA, a3, a4, b7, a5, i, b8, dB, u, T, dC int32
	var dD, dE, a6, dF, ap, a7, v, dG, dH, dI, dJ, dK, a8, dL, dM, dN int32
	var dO, b9, aq, a9, w, dP, dQ, dR, dS, dT, x, U, dU, dV, dW, ba int32
	var dX, ar, bb, y, dY, dZ, d0, d1, d2, bc, d3, d4, d5, d6, V, ca int32
	var as, cb, bd, at, cc, d7, W, X, Y, cd, au, d8, Z, ce, cf, cg int32
	var d9, ch, ea, eb, ci, cj, ec, ed, ck, cl, av, be, bf, bg, bh, bi int32
	var bj, bk, bl, cm, cn, co, cp, cq, aw, aa, bm, ee, ax, ef, cr, bn int32
	var ay, cs, eg, z, ab, eh, ei, ej, bo, ek, az, bp, A, el, em, en int32
	var eo, ep, bq, eq, er, es, et, ct, aA, br, B, eu, ev, ew, ex, ey int32
	var C, ac, ez, eA, eB, bs, eC, aB, bt, D, eD, eE, eF, eG, eH, bu int32
	var eI, eJ, eK, eL, ad, cu, aC, cv, aD, cw, cx int32
	var eM, aE, E, e, eN, eO, aF, F, f, j, cy, cz, cA, cB, aG, G float64
	var eP, eQ, eR, ae, cC, cD, aH, H, eS, eT, aI, cE, cF, aJ, eU, k float64
	var cG, bv, bw, bx, by, cH, cI, cJ, eV, cK float64
	var eW, eX, eY, cL, eZ, e0, cM, e1, e2, e3, e4, cN, e5, e6, I, e7 int64
	var e8, e9, fa, fb, fc, cO, fd, fe, ff, fg, cP, fh, fi, fj, fk, cQ int64
	var cR, fl, bz, cS, fm, fn, fo, af, fp, fq, fr, fs, ft, fu, fv, fw int64
	var bA, bB, cT, fx, fy, aK, fz, fA, cU, cV, fB, cW, fC, fD, cX, fE int64
	var fF, fG, fH, cY, fI, fJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c5, dd, dg, dn, dv, dy, dD, dL, dO, dV, d3, d6, ei, eq, et, eA
	_, _ = eI, eL
	cZ = 0
	c0 = m.G0
	b = c0 - 256
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = c + base.I32_trunc_sat_f64_u(eM)
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if bC != -1 {
		g = bC
		goto r
	}
	aE = float64(0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c+(c1-ag)+-4)))
	if ah < 0 {
		e = aE
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= J {
		goto N
	}
	K = 1
f:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 < aL {
		goto O
	}
	if ah < ag {
		e = aE
		goto a
	}
	E = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ah-ag), base.F64_convert_i32_u(K)))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aM = base.I32_trunc_sat_f64_s(E)
P:
	if aM < 0 {
		e = aE
		goto a
	}
	bH = aM
Q:
	e = base.F64_convert_i32_u(bH)
a:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_s(e)
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eN = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = c + base.I32_trunc_sat_f64_u(eN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	if aO&33 != 32 {
		aQ = cZ
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bL = 0
	if bL < bK {
		goto R
	}
	aP = bL
S:
	if aP <= g {
		aQ = aP
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eX
g:
	m.G0 = b + 256
	return
N:
	if !(85 <= uint32(J)) {
		K = 2
		goto f
	}
	if !(87 <= uint32(J)) {
		K = 4
		goto f
	}
	if J == 90 {
		goto T
	}
	bD = 8
U:
	if J == 89 {
		goto V
	}
	bE = bD
W:
	K = bE
	goto f
T:
	bD = 4
	goto U
V:
	bE = 2
	goto W
s:
	if base.F64_lt(E, float64(0)) != 0 {
		goto X
	}
	bF = 2147483647
Y:
	if base.F64_ne(E, E) != 0 {
		goto Z
	}
	bG = bF
aa:
	aM = bG
	goto P
O:
	if aL*K+ag <= ah {
		bH = aL
		goto Q
	}
	e = aE
	goto a
X:
	bF = -2147483648
	goto Y
Z:
	bG = 0
	goto aa
t:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ab
	}
	bI = 2147483647
ac:
	if base.F64_ne(e, e) != 0 {
		goto ad
	}
	bJ = bI
ae:
	g = bJ
	goto r
ab:
	bI = -2147483648
	goto ac
ad:
	bJ = 0
	goto ae
u:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cL = eY & 4294967295
	aR = base.B2i32(aN == 195) & base.B2i32(cL == 195)
	eO = *(*float64)(unsafe.Add(a, uint32(l3)))
	L = c + base.I32_trunc_sat_f64_u(eO)
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if bM != -1 {
		n = bM
		goto v
	}
	aF = float64(0)
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c+(c2-aj)+-4)))
	if ak < 0 {
		f = aF
		goto b
	}
	N = base.I32_wrap_i64(cL)
	if 83 <= N {
		goto af
	}
	O = 1
h:
	aS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if -1 < aS {
		goto ag
	}
	if ak < aj {
		f = aF
		goto b
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(O)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aT = base.I32_trunc_sat_f64_s(F)
ah:
	if aT < 0 {
		f = aF
		goto b
	}
	bR = aT
ai:
	f = base.F64_convert_i32_u(bR)
b:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto x
	}
	n = base.I32_trunc_sat_f64_s(f)
v:
	aU = n + g
	if aR == 0 {
		j = float64(0)
		goto y
	}
	bU = aU + 24
	if uint32(bU) < 8193 {
		goto aj
	}
	c3 = m.G0
	o = c3 - 32
	m.G0 = o
	P = bU
z:
	c4 = *(*int32)(unsafe.Add(a, _consts[63]))
	if c4 != 0 {
		goto ak
	}
	Fn10023(m)
	a = m.M
	goto z
R:
	aP = bK
	goto S
af:
	if !(85 <= uint32(N)) {
		O = 2
		goto h
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto h
	}
	if N == 90 {
		goto al
	}
	bN = 8
am:
	if N == 89 {
		goto an
	}
	bO = bN
ao:
	O = bO
	goto h
al:
	bN = 4
	goto am
an:
	bO = 2
	goto ao
w:
	if base.F64_lt(F, float64(0)) != 0 {
		goto ap
	}
	bP = 2147483647
aq:
	if base.F64_ne(F, F) != 0 {
		goto ar
	}
	bQ = bP
as:
	aT = bQ
	goto ah
ag:
	if aS*O+aj <= ak {
		bR = aS
		goto ai
	}
	f = aF
	goto b
ap:
	bP = -2147483648
	goto aq
ar:
	bQ = 0
	goto as
x:
	if base.F64_lt(f, float64(0)) != 0 {
		goto at
	}
	bS = 2147483647
au:
	if base.F64_ne(f, f) != 0 {
		goto av
	}
	bT = bS
aw:
	n = bT
	goto v
at:
	bS = -2147483648
	goto au
av:
	bT = 0
	goto aw
y:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	a2 = base.I32_trunc_sat_f64_s(j)
ax:
	bY = aO & 1
	bZ = aU + 16
	if aQ <= g {
		goto ay
	}
	b0 = 0
	cy = float64(0)
	be = bZ
	bf = b0
	bv = cy
	bA = 195
	bg = b0
	bh = a2
	bw = cy
az:
	if bY == 0 {
		cm = be
		cn = bf
		cH = bv
		cT = bA
		co = bg
		cp = bh
		cI = bw
		goto aA
	}
	bi = be
	bj = bf
	bx = bv
	bB = bA
	bk = bg
	bl = bh
	by = bw
B:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	cm = bi
	cn = bj
	cH = bx
	cT = bB
	co = bk
	cp = bl
	cI = by
aA:
	if base.F64_ne(cH, float64(0)) != 0 {
		cq = cm
		aw = cn
		aK = cT
		aa = co
		bm = cp
		cJ = cI
		goto C
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fy
	goto g
c:
	j = base.F64_convert_i32_u(ao)
	goto y
aj:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU+31)>>3))+uint32(_consts[64]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[65]))))
	aY = bV * 12
	q = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[66])))
	dh = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[67])))
	if uint32(dh) <= uint32(q) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[66]))) = q + am
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[68]))
	dk = 254
	*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(q)>>4)))) = uint8(dk)
	if am == di {
		ao = q
		goto c
	}
	base.MemoryFill(m, c+q, int32(0), am)
	ao = q
	goto c
aC:
	ao = aX
	goto c
aD:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = de
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	e2 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(e2) >> 20)
	df = *(*int32)(unsafe.Add(a, _consts[71]))
	dg = Fn9991(m, df, 33555012, o)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = o + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[66]))) = p + al
	c9 = *(*int32)(unsafe.Add(a, _consts[68]))
	da = -2
	*(*uint8)(unsafe.Add(a, uint32(c9+int32(uint32(p)>>4)))) = uint8(da)
	if al == 0 {
		aX = p
		goto i
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dc+p, db, al)
	aX = p
	goto i
ak:
	c5 = 0
	eZ = *(*int64)(unsafe.Add(a, _consts[72]))
	e0 = *(*int64)(unsafe.Add(a, _consts[73]))
	cM = eZ + e0
	e1 = Fn10050(m)
	a = m.M
	if cM < e1 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, cM)
	a = m.M
aF:
	if !(uint32(P) < 8193) {
		c6 = Fn10052(m, P, 0)
		a = m.M
		aX = c6
		goto i
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[64]))))
	c7 = Fn10048(m, aV)
	a = m.M
	if c7 == 0 {
		goto aD
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[65]))))
	aW = aV * 12
	p = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[66])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[67])))
	if uint32(c8) <= uint32(p) {
		P = al
		goto z
	}
	goto aE
aB:
	dl = m.G0
	r = dl - 32
	m.G0 = r
	Q = am
D:
	dm = *(*int32)(unsafe.Add(a, _consts[63]))
	if dm != 0 {
		goto aG
	}
	Fn10023(m)
	a = m.M
	goto D
aH:
	ao = a1
	goto c
aI:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = dw
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	e6 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(e6) >> 20)
	dx = *(*int32)(unsafe.Add(a, _consts[71]))
	dy = Fn9991(m, dx, 33555012, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = r + 32
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[66]))) = s + an
	dr = *(*int32)(unsafe.Add(a, _consts[68]))
	ds = -2
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(s)>>4)))) = uint8(ds)
	if an == 0 {
		a1 = s
		goto j
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, du+s, dt, an)
	a1 = s
	goto j
aG:
	dn = 0
	e3 = *(*int64)(unsafe.Add(a, _consts[72]))
	e4 = *(*int64)(unsafe.Add(a, _consts[73]))
	cN = e3 + e4
	e5 = Fn10050(m)
	a = m.M
	if cN < e5 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, cN)
	a = m.M
aK:
	if !(uint32(Q) < 8193) {
		do = Fn10052(m, Q, 0)
		a = m.M
		a1 = do
		goto j
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[64]))))
	dp = Fn10048(m, aZ)
	a = m.M
	if dp == 0 {
		goto aI
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[65]))))
	a0 = aZ * 12
	s = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[66])))
	dq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[67])))
	if uint32(dq) <= uint32(s) {
		Q = an
		goto D
	}
	goto aJ
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aL
	}
	bW = 2147483647
aM:
	if base.F64_ne(j, j) != 0 {
		goto aN
	}
	bX = bW
aO:
	a2 = bX
	goto ax
aL:
	bW = -2147483648
	goto aM
aN:
	bX = 0
	goto aO
C:
	if aR != 0 {
		goto aP
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fA
	Fn9565(m, b+240, b+32, aN, aw, g)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto k
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	eV = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	fB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = fB
	Fn10122(m, b+208, b+16, b)
	a = m.M
	cK = *(*float64)(unsafe.Add(a, uint32(b)+208))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if cW&-129 != 67 {
		goto aQ
	}
	ax = -32
aR:
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[74])))
	if ef != base.I32_trunc_sat_f64_u(cK) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[75]))) = 0
aS:
	cr = ax + 4
	if cr != 0 {
		ax = cr
		goto aR
	}
aQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	*(*float64)(unsafe.Add(a, uint32(l0))) = cK
	goto g
ay:
	b1 = aO & 144
	if b1 != 0 {
		goto aT
	}
	cz = float64(0)
aU:
	b2 = 4
	cA = float64(0)
	b3 = 0
	b4 = aQ
	t = bZ
	cB = cA
	I = 195
	R = b3
	h = b3
	S = a2
	aG = cA
aV:
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fa
	Fn8839(m, b+240, b+192, b+176, 2, b4)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto E
	}
	d = base.I32_trunc_sat_f64_s(G)
aW:
	if d != -1 {
		goto aX
	}
	be = t
	bf = R
	bv = cB
	bA = I
	bg = h
	bh = S
	bw = aG
	goto az
aT:
	cz = float64(1)
	goto aU
k:
	return
E:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aY
	}
	b5 = 2147483647
aZ:
	if base.F64_ne(G, G) != 0 {
		goto a0
	}
	b6 = b5
a1:
	d = b6
	goto aW
aY:
	b5 = -2147483648
	goto aZ
a0:
	b6 = 0
	goto a1
aX:
	dA = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[76]))
	if aR == dA {
		goto a2
	}
	a4 = a3 - R
	b7 = a4 + h
	a5 = b7 + n
	if t < a5 {
		goto a3
	}
	bd = t
	at = S
F:
	cc = c + at + 4
	if a4 == 0 {
		goto a4
	}
	base.MemoryCopy(m, cc+h, l+b2+R, a4)
a4:
	if n == 0 {
		goto a5
	}
	base.MemoryCopy(m, cc+b7, L+b2, n)
a5:
	W = bd
	af = I
	X = a5
	Y = at
	ae = aG
a6:
	if bY == 0 {
		cq = W
		aw = d
		aK = af
		aa = X
		bm = Y
		cJ = ae
		goto C
	}
	if d != a3 {
		av = d
		goto l
	}
	if d < g {
		goto a7
	}
	bi = W
	bj = d
	bx = float64(1)
	bB = af
	bk = X
	bl = Y
	by = ae
	goto B
a2:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fk
	Fn9565(m, b+240, b+160, aN, R, a3)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto k
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	fl = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fl
	Fn10122(m, b+208, b+144, b+128)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+216))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	cS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fn
	Fn10122(m, b+224, b+112, b+96)
	a = m.M
	eR = *(*float64)(unsafe.Add(a, uint32(b)+224))
	fo = *(*int64)(unsafe.Add(a, uint32(b)+232))
	W = t
	af = fo
	X = h
	Y = S
	ae = eR
	goto a6
a3:
	i = t
a8:
	if i < a5 {
		i = i << 1
		goto a8
	}
	b8 = i + 8
	if uint32(b8) < 8193 {
		goto a9
	}
	dB = m.G0
	u = dB - 32
	m.G0 = u
	T = b8
G:
	dC = *(*int32)(unsafe.Add(a, _consts[63]))
	if dC != 0 {
		goto ba
	}
	Fn10023(m)
	a = m.M
	goto G
d:
	ca = 2147483647
	if uint32(V) < uint32(ca) {
		goto bb
	}
	as = ca
bc:
	if h == 0 {
		bd = i
		at = as
		goto F
	}
	cb = 4
	base.MemoryCopy(m, c+as+cb, c+S+cb, h)
	bd = i
	at = as
	goto F
a9:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+15)>>3))+uint32(_consts[64]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[65]))))
	a9 = b9 * 12
	w = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[66])))
	dP = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[67])))
	if uint32(dP) <= uint32(w) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[66]))) = w + aq
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[68]))
	dS = 254
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(w)>>4)))) = uint8(dS)
	if aq == dQ {
		V = w
		goto d
	}
	base.MemoryFill(m, c+w, int32(0), aq)
	V = w
	goto d
be:
	V = a8
	goto d
bf:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = dM
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	fe = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(fe) >> 20)
	dN = *(*int32)(unsafe.Add(a, _consts[71]))
	dO = Fn9991(m, dN, 33555012, u)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = u + 32
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[66]))) = v + ap
	dH = *(*int32)(unsafe.Add(a, _consts[68]))
	dI = -2
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(v)>>4)))) = uint8(dI)
	if ap == 0 {
		a8 = v
		goto m
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dK+v, dJ, ap)
	a8 = v
	goto m
ba:
	dD = 0
	fb = *(*int64)(unsafe.Add(a, _consts[72]))
	fc = *(*int64)(unsafe.Add(a, _consts[73]))
	cO = fb + fc
	fd = Fn10050(m)
	a = m.M
	if cO < fd {
		goto bh
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, cO)
	a = m.M
bh:
	if !(uint32(T) < 8193) {
		dE = Fn10052(m, T, 0)
		a = m.M
		a8 = dE
		goto m
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[64]))))
	dF = Fn10048(m, a6)
	a = m.M
	if dF == 0 {
		goto bf
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[65]))))
	a7 = a6 * 12
	v = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[66])))
	dG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[67])))
	if uint32(dG) <= uint32(v) {
		T = ap
		goto G
	}
	goto bg
bd:
	dT = m.G0
	x = dT - 32
	m.G0 = x
	U = aq
H:
	dU = *(*int32)(unsafe.Add(a, _consts[63]))
	if dU != 0 {
		goto bi
	}
	Fn10023(m)
	a = m.M
	goto H
bj:
	V = bc
	goto d
bk:
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = d4
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	fi = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(fi) >> 20)
	d5 = *(*int32)(unsafe.Add(a, _consts[71]))
	d6 = Fn9991(m, d5, 33555012, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = x + 32
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[66]))) = y + ar
	dZ = *(*int32)(unsafe.Add(a, _consts[68]))
	d0 = -2
	*(*uint8)(unsafe.Add(a, uint32(dZ+int32(uint32(y)>>4)))) = uint8(d0)
	if ar == 0 {
		bc = y
		goto n
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, d2+y, d1, ar)
	bc = y
	goto n
bi:
	dV = 0
	ff = *(*int64)(unsafe.Add(a, _consts[72]))
	fg = *(*int64)(unsafe.Add(a, _consts[73]))
	cP = ff + fg
	fh = Fn10050(m)
	a = m.M
	if cP < fh {
		goto bm
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, cP)
	a = m.M
bm:
	if !(uint32(U) < 8193) {
		dW = Fn10052(m, U, 0)
		a = m.M
		bc = dW
		goto n
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[64]))))
	dX = Fn10048(m, ba)
	a = m.M
	if dX == 0 {
		goto bk
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[65]))))
	bb = ba * 12
	y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[66])))
	dY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[67])))
	if uint32(dY) <= uint32(y) {
		U = ar
		goto H
	}
	goto bl
bb:
	as = V
	goto bc
l:
	cG = float64(1)
	if av <= g {
		b4 = av
		t = W
		cB = cG
		I = af
		R = d
		h = X
		S = Y
		aG = ae
		goto aV
	}
	bi = W
	bj = d
	bx = cG
	bB = af
	bk = X
	bl = Y
	by = ae
	goto B
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	cC = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = cz
	if b1 != 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	cD = base.F64_add(cC, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = cD
	k = cD
bo:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto I
	}
	av = base.I32_trunc_sat_f64_s(k)
	goto l
bn:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fu
	cd = b + 208
	au = b + 80
	d8 = m.G0
	Z = d8 - 16
	m.G0 = Z
	aH = *(*float64)(unsafe.Add(a, uint32(b+64)))
	H = base.F64_add(aH, float64(1))
	eS = *(*float64)(unsafe.Add(a, uint32(b+48)))
	if base.F64_eq(eS, float64(0)) != 0 {
		aJ = H
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	eT = *(*float64)(unsafe.Add(a, uint32(au)))
	cf = base.I32_trunc_sat_f64_u(eT)
	cg = *(*int32)(unsafe.Add(a, uint32(ce+cf)))
	if cg != -1 {
		ch = cg
		goto bp
	}
	fv = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = fw
	d9 = Fn9182(m, Z)
	a = m.M
	ch = d9
bp:
	if base.F64_ge(H, base.F64_convert_i32_s(ch)) != 0 {
		aJ = H
		goto o
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if ea != 67 {
		aJ = H
		goto o
	}
	aI = base.F64_add(base.F64_add(aH, aH), base.F64_convert_i32_u(cf))
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto J
	}
	ci = base.I32_trunc_sat_f64_s(aI)
bq:
	cj = ce + ci
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+6)))
	if uint32((ec+8192)&65535) < 64512 {
		goto br
	}
	cE = base.F64_add(aH, float64(2))
bs:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+4)))
	if ed&64512 != 55296 {
		goto bt
	}
	cF = cE
bu:
	aJ = cF
o:
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(cd))) = aJ
	m.G0 = Z + 16
	eU = *(*float64)(unsafe.Add(a, uint32(b)+208))
	k = eU
	goto bo
J:
	eb = Fn10005(m, aI)
	a = m.M
	ci = eb
	goto bq
br:
	cE = H
	goto bs
bt:
	cF = H
	goto bu
I:
	if base.F64_lt(k, float64(0)) != 0 {
		goto bv
	}
	ck = 2147483647
bw:
	if base.F64_ne(k, k) != 0 {
		goto bx
	}
	cl = ck
by:
	av = cl
	goto l
bv:
	ck = -2147483648
	goto bw
bx:
	cl = 0
	goto by
aP:
	bn = g - aw
	ay = aa + bn
	if cq < ay {
		goto bz
	}
	aD = bm
K:
	cw = c + aD
	if bn == 0 {
		goto bA
	}
	cx = 4
	base.MemoryCopy(m, cw+aa+cx, l+aw+cx, bn)
bA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(aD)
	*(*int32)(unsafe.Add(a, uint32(cw))) = ay
	goto g
bz:
	cs = ay + 8
	if uint32(cs) < 8193 {
		goto bB
	}
	eg = m.G0
	z = eg - 32
	m.G0 = z
	ab = cs
L:
	eh = *(*int32)(unsafe.Add(a, _consts[63]))
	if eh != 0 {
		goto bC
	}
	Fn10023(m)
	a = m.M
	goto L
e:
	cu = 2147483647
	if uint32(ad) < uint32(cu) {
		goto bD
	}
	aC = cu
bE:
	if aa == 0 {
		aD = aC
		goto K
	}
	cv = 4
	base.MemoryCopy(m, c+aC+cv, c+bm+cv, aa)
	aD = aC
	goto K
bB:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+15)>>3))+uint32(_consts[64]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[65]))))
	br = ct * 12
	B = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[66])))
	eu = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[67])))
	if uint32(eu) <= uint32(B) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[66]))) = B + aA
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[68]))
	ex = 254
	*(*uint8)(unsafe.Add(a, uint32(ew+int32(uint32(B)>>4)))) = uint8(ex)
	if aA == ev {
		ad = B
		goto e
	}
	base.MemoryFill(m, c+B, int32(0), aA)
	ad = B
	goto e
bG:
	ad = bq
	goto e
bH:
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = er
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	fF = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fF) >> 20)
	es = *(*int32)(unsafe.Add(a, _consts[71]))
	et = Fn9991(m, es, 33555012, z)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = z + 32
	goto bG
bI:
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[66]))) = A + az
	em = *(*int32)(unsafe.Add(a, _consts[68]))
	en = -2
	*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(A)>>4)))) = uint8(en)
	if az == 0 {
		bq = A
		goto p
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ep+A, eo, az)
	bq = A
	goto p
bC:
	ei = 0
	fC = *(*int64)(unsafe.Add(a, _consts[72]))
	fD = *(*int64)(unsafe.Add(a, _consts[73]))
	cX = fC + fD
	fE = Fn10050(m)
	a = m.M
	if cX < fE {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, cX)
	a = m.M
bJ:
	if !(uint32(ab) < 8193) {
		ej = Fn10052(m, ab, 0)
		a = m.M
		bq = ej
		goto p
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[64]))))
	ek = Fn10048(m, bo)
	a = m.M
	if ek == 0 {
		goto bH
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[65]))))
	bp = bo * 12
	A = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[66])))
	el = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[67])))
	if uint32(el) <= uint32(A) {
		ab = az
		goto L
	}
	goto bI
bF:
	ey = m.G0
	C = ey - 32
	m.G0 = C
	ac = aA
M:
	ez = *(*int32)(unsafe.Add(a, _consts[63]))
	if ez != 0 {
		goto bK
	}
	Fn10023(m)
	a = m.M
	goto M
bL:
	ad = bu
	goto e
bM:
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = eJ
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	fJ = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(fJ) >> 20)
	eK = *(*int32)(unsafe.Add(a, _consts[71]))
	eL = Fn9991(m, eK, 33555012, C)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = C + 32
	goto bL
bN:
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[66]))) = D + aB
	eE = *(*int32)(unsafe.Add(a, _consts[68]))
	eF = -2
	*(*uint8)(unsafe.Add(a, uint32(eE+int32(uint32(D)>>4)))) = uint8(eF)
	if aB == 0 {
		bu = D
		goto q
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eH+D, eG, aB)
	bu = D
	goto q
bK:
	eA = 0
	fG = *(*int64)(unsafe.Add(a, _consts[72]))
	fH = *(*int64)(unsafe.Add(a, _consts[73]))
	cY = fG + fH
	fI = Fn10050(m)
	a = m.M
	if cY < fI {
		goto bO
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, cY)
	a = m.M
bO:
	if !(uint32(ac) < 8193) {
		eB = Fn10052(m, ac, 0)
		a = m.M
		bu = eB
		goto q
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[64]))))
	eC = Fn10048(m, bs)
	a = m.M
	if eC == 0 {
		goto bM
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[65]))))
	bt = bs * 12
	D = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[66])))
	eD = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[67])))
	if uint32(eD) <= uint32(D) {
		ac = aB
		goto M
	}
	goto bN
bD:
	aC = ad
	goto bE
}
