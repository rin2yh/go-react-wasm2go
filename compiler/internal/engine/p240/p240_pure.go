package p240

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p239"
	"unsafe"
)

func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, u, f, g, ah, h, o, ai, v, w, x int32
	var aj, ak, y, al, am, an, z, ao, ap, A, aq, d, B, i, ar, j int32
	var p, as, C, D, E, at, au, F, av, aw, k, ax, G, ay, az, aA int32
	var e, H, l, aB, n, q, aC, I, J, K, aD, aE, L, aF, aG, aH int32
	var aI int32
	var c, aJ, aK, N, aL, aM, aN, aO, aP, aQ, aR, aS, O, P, Q, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, r, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, R, S, T, bd, be, bf, bg, bh, bi, U, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, s, t, bC, bD, bE, bF, V, bG, bH, bI, W, X, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS int64
	var Y, Z, bT, bU, bV, aa, ab, bW, bX, bY, bZ, b0, b1, b2, b3 float64
	ac = m.G0
	b = ac - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+688)) < 131073 {
		goto d
	}
	Fn8678(m, b+688)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	Fn10157(m, b+672, b+496, 146256, 3589080)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(N+-1) {
		goto k
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+672))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto e
	}
b:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	Fn10157(m, b+560, b+368, 149920, 3589296)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a4
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		d = z
		goto f
	}
	e = z
c:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bx
	H = 0
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto m
	}
	l = H
n:
	if l == 0 {
		n = H
		goto o
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = aB
o:
	if n == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[2])))
	if int32(uint32(q)>>16) != n {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	I = e + aC
	J = q & 65535
	K = J << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	b2 = *(*float64)(unsafe.Add(a, uint32(I+K+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b2
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	Fn9870(m, b+560, b+160, b+144, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	L = e + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	b3 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	Fn10157(m, b+640, b+112, 376, 3589656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	Fn8763(m, b+528, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = 4687662271906709504
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	Fn9218(m, b+624, b+80, b+64, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		m.G0 = b + 2736
		return
	}
a:
	return
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aO
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto p
	}
	g = u
q:
	if g == 0 {
		h = u
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = ah
r:
	if h == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(o)>>16) != h {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	v = f + ai
	w = o & 65535
	x = w << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aQ
	bU = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bU
s:
	O = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	ak = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	y = f + ak
	bV = *(*float64)(unsafe.Add(a, uint32(y)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bV
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	Fn10157(m, b+592, b+448, 302576, 3589224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn9876(m, b+560, b+432, b+416, b+400, b+384)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
k:
	if N == 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	ag = Fn10003(m, b+480)
	a = m.M
	if ag == 0 {
		goto b
	}
	goto e
p:
	g = base.I32_trunc_sat_f64_u(bT)
	goto q
i:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	Fn9162(m, b+560, b+464, 245448, 3589152)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	B = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto t
	}
	i = B
u:
	if i == 0 {
		j = B
		goto v
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ar
v:
	if j == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(p)>>16) != j {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	C = d + as
	D = p & 65535
	E = D << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	bX = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bX
w:
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	au = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	F = d + au
	bY = *(*float64)(unsafe.Add(a, uint32(F)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bY
	T = int64(*(*uint8)(unsafe.Add(a, uint32(F)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	Fn10157(m, b+560, b+320, 302608, 3589440)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	Fn10157(m, b+560, b+304, 149920, 3589512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	Fn9120(m, b+576, 2)
	a = m.M
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	k = d + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bi)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bZ
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ax)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if G != 0 {
		goto x
	}
	ay = Fn10115(m, 309496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ay)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	Fn9394(m, b+560, b+288, 2224896, b+272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
y:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	Fn9933(m, b+560, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = d
	goto c
l:
	if r == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[1]))
		e = ao
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	ap = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn10003(m, b+352)
	a = m.M
	if aq == ap {
		e = A
		goto c
	}
	d = A
	goto f
t:
	i = base.I32_trunc_sat_f64_u(bW)
	goto u
j:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	Fn9162(m, b+560, b+336, 245448, 3589368)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(G)
	goto y
m:
	l = base.I32_trunc_sat_f64_u(b1)
	goto n
g:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	Fn9162(m, b+560, b+176, 309440, 3589584)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, Y, Z, i, p, d, j, aa, q, ab, ac, r, k, ad, s int32
	var ae, af, t, l, ag, u, ah, ai, v, n, aj, w, ak, al, x, f int32
	var y, am, an, g, z, e, ao, ap, A, aq, ar, as, at, au, av, B int32
	var c, C, o, D, aw, ax, ay, az int32
	var h, E, aA, aB, aC, aD, F, aE, aF, aG, aH, G, aI, aJ, aK, aL int64
	var H, aM, aN, aO, aP, I, aQ, aR, aS, J, aT, aU, K, aV, aW, aX int64
	var L, aY, aZ, N, O, P, a0, a1, a2, Q int64
	var R, S, T, U, V, W, a3, a4 float64
	X = m.G0
	b = X - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	i = Fn10114(m, l1, 4)
	a = m.M
	p = 2
	Fn9120(m, b+416, p)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(b)+416))
	j = d + base.I32_trunc_sat_f64_u(R)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694860568375328768
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694860499655852032
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if q != 0 {
		goto c
	}
	ab = Fn10115(m, 769912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(ab)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	Fn9394(m, b+320, b+208, 2510664, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	r = 2
	Fn9120(m, b+400, r)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+400))
	k = d + base.I32_trunc_sat_f64_u(S)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694860568375328768
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694832187231436800
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if s != 0 {
		goto e
	}
	ae = Fn10115(m, 769944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	Fn9394(m, b+320, b+176, 2510736, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	t = 2
	Fn9120(m, b+384, t)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = d + base.I32_trunc_sat_f64_u(T)
	ag = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694861393009049600
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694861255570096128
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if u != 0 {
		goto g
	}
	ah = Fn10115(m, 770008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ah)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	Fn9394(m, b+320, b+144, 2510808, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	v = 2
	Fn9120(m, b+368, v)
	a = m.M
	U = *(*float64)(unsafe.Add(a, uint32(b)+368))
	n = d + base.I32_trunc_sat_f64_u(U)
	aj = 50115
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4694861393009049600
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4694861255570096128
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if w != 0 {
		goto i
	}
	ak = Fn10115(m, 770040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ak)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn9394(m, b+320, b+112, 2510880, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	x = 4
	Fn9120(m, b+352, x)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+352))
	f = d + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = S
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = R
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = T
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = U
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if y != 0 {
		goto k
	}
	am = Fn10115(m, 770072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(am)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn9394(m, b+320, b+80, 2510952, b+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
l:
	g = d + i
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = V
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto m
	}
	Fn10056(m, i)
	a = m.M
m:
	z = 7
	Fn9120(m, b+320, z)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	W = *(*float64)(unsafe.Add(a, uint32(b)+416))
	e = d + base.I32_trunc_sat_f64_u(W)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ao)
	ap = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(e)+19)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694862629959630848
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694862492520677376
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4694862698679107584
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 4694862836118061056
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 4694862973557014528
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 4694863042276491264
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if A != 0 {
		goto n
	}
	aq = Fn10115(m, 770192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aq)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn9394(m, b+320, b+48, 2511024, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
o:
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = W
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto p
	}
	Fn10056(m, i)
	a = m.M
p:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	au = Fn10113(m, at+6499, as)
	a = m.M
	av = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(au)
	Fn10056(m, i)
	a = m.M
	B = 28
	Fn9120(m, b+320, B)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = d + base.I32_trunc_sat_f64_u(a3)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694863729471258624
	N = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	O = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694863935629688832
	o = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694864210507595776
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694864347946549248
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694864554104979456
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694864691543932928
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694864828982886400
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694864966421839872
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694865172580270080
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694865378738700288
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694865584897130496
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694865859775037440
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694865997213990912
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = N
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(B)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if D != 0 {
		goto q
	}
	aw = Fn10115(m, 770544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(aw)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn9394(m, b+320, b+16, 2511096, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
r:
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = a4
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto s
	}
	Fn10056(m, i)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	az = Fn10113(m, ay+6500, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(az)
	m.G0 = b + 2480
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(w)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(A)
	goto o
q:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	goto r
}
func Fn1029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, b, U, V, W, d, k, X, Y, Z, aa, ab, l, j, e, ac int32
	var ad, ae, af, ag, ah, f, g, n, ai, aj, ak, al, am, an, h, i int32
	var o, ao, ap, aq, ar, as, at, au int32
	var c, av, aw, ax, ay, az, aA, aB, p, aC, aD, aE, aF, aG, aH, aI int64
	var q, aJ, aK, aL, aM, aN, aO, aP, aQ, r, aR, aS, s, aT, aU, t int64
	var u, aV, aW, v, w, aX, aY, aZ, a0, a1, a2, x, a3, a4, a5, y int64
	var a6, a7, z, A, a8, a9, B, C, ba, bb, bc, bd, be, bf, bg, bh int64
	var D, bi, bj, bk, bl, bm, E, F, bn, bo, G, H, I, J, bp, bq int64
	var br, bs, K, L, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, N, O, P, Q, R, S float64
	T = m.G0
	b = T - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+864)) < 131073 {
		goto g
	}
	Fn8678(m, b+864)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if av&4294967167 == 67 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	Fn10004(m, l0, b+592, b+576)
	a = m.M
d:
	m.G0 = b + 2912
	return
a:
	return
h:
	Fn10017(m, 42, 96968)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	k = d + l1
	bD = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bD
	p = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	aC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	Fn10157(m, b+800, b+560, 244040, 4373376)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	Fn9870(m, b+848, b+544, b+528, b+512)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if q == 0 {
		goto h
	}
	if q != 7 {
		goto l
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		goto h
	}
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	Fn10157(m, b+784, b+496, 466424, 4373448)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	Fn10157(m, b+768, b+480, 466440, 4373520)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	Fn10157(m, b+752, b+464, 466456, 4373592)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 0
	j = Fn10106(m, l, 2)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	Fn10109(m, j, l, b+448)
	a = m.M
	e = d + j
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(j)
	r = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(r+-1) {
		goto m
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+768))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto e
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae == 0 {
		goto n
	}
	t = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	aV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	Fn9303(m, b+720, b+400, b+384, -378767545)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	Fn9870(m, b+832, b+368, b+352, b+336)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(y+-1) {
		goto o
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+752))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto i
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ap == 0 {
		goto p
	}
	E = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn9303(m, b+720, b+128, b+112, -2121884290)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = H
	I = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	Fn9870(m, b+720, b+96, b+80, b+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bs
q:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto r
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
k:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(s+-1) {
		goto s
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto f
	}
	goto b
m:
	if r == 0 {
		goto e
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	ac = Fn10003(m, b+432)
	a = m.M
	if ac != 0 {
		goto f
	}
	goto e
s:
	if s == 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	ad = Fn10003(m, b+416)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto f
n:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	f = Fn10049(m, ah, 72)
	a = m.M
	g = d + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn10109(m, f, n, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(f)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	Fn9301(m, b+832, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
i:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak == 0 {
		goto t
	}
	z = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	Fn9303(m, b+720, b+256, b+240, -378767545)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	Fn9870(m, b+720, b+224, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bf
	goto c
o:
	if y == 0 {
		goto c
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	aj = Fn10003(m, b+272)
	a = m.M
	if aj == 0 {
		goto c
	}
	goto i
t:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	h = Fn10049(m, an, 72)
	a = m.M
	i = d + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	Fn10109(m, h, o, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(h)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	Fn9301(m, b+720, b+160, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bm
	goto c
p:
	K = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn9192(m, b+720, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	goto q
r:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto d
}
func Fn1371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, E, c, i, as, j, s, at, F, G int32
	var H, au, av, aw, ax, ay, I, t, J, k, l, e, K, az, aA, L int32
	var aB, aC, u, aD, aE, aF, N, aG, n, aH, o, v, aI, O, P, Q int32
	var aJ, R, aK, aL, p, w, aM, S, T, U, aN, V, f, aO, aP, W int32
	var aQ, aR, aS, aT int32
	var d, aU, aV, aW, aX, aY, aZ, X, a0, a1, a2, a3, a4, a5, x, a6 int64
	var a7, a8, Y, Z, a9, ba, bb, bc, aa, ab, bd, be, bf, bg, bh, g int64
	var bi, y, ac, bj, bk, z, bl, bm, A, h, ad, ae, bn, bo, q, bp int64
	var bq, br, bs, B, bt, bu, bv, bw, bx, by, af, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, ag int64
	var ah, ai, bN, bO, bP, bQ, bR, bS, aj, bT, C, D, bU, ak, al, r float64
	var bV, bW, bX, bY float64
	am = m.G0
	b = am - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+592)) < 131073 {
		goto i
	}
	Fn8678(m, b+592)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	Fn10157(m, b+576, b+368, 667648, 5900712)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	Fn9881(m, b+448, b+352, b+336)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(X+-1) {
		goto n
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto d
	}
b:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2640
	return
a:
	return
d:
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto o
	}
	i = E
p:
	if i == 0 {
		j = E
		goto q
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = as
q:
	if j == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(s)>>16) != j {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	F = c + at
	G = s & 65535
	H = G << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	bO = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bO
r:
	x = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	if x == 0 {
		goto b
	}
	if x != 7 {
		goto s
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bP) == 0 {
		goto b
	}
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn10157(m, b+432, b+288, 596912, 5900856)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	Fn9881(m, b+560, b+272, b+256)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	Fn10157(m, b+544, b+240, 243488, 5900928)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(b)+552)))
	if ab == 72 {
		goto t
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	Fn9115(m, b+528, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	Fn10116(m, b+208)
	a = m.M
t:
	I = base.I32_trunc_sat_f64_u(bQ)
	t = c + I
	J = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto u
	}
	k = J
v:
	l = c + k
	e = J
w:
	if ab != 72 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K <= e {
		goto e
	}
	if uint32(K) <= uint32(e) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(az) <= uint32(e) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aA+e<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	C = base.F64_reinterpret_i64(g)
	z = 1
k:
	r = C
	n = e + 1
	q = z
f:
	if k != 0 {
		goto z
	}
	o = 0
A:
	if o == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+5901000+o<<2&28)))
	if int32(uint32(v)>>16) != o {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = c + aI
	P = v & 65535
	Q = P << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	R = O + Q + v&65528 + 8
	B = bp
B:
	bV = *(*float64)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	bt = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	Fn10157(m, b+496, b+112, 686680, 5901072)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if k != 0 {
		goto C
	}
	p = 0
D:
	if p == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+5901144+p<<2&28)))
	if int32(uint32(w)>>16) != p {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	S = c + aM
	T = w & 65535
	U = T << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	bW = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bW
E:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	V = 3
	Fn9120(m, b+464, V)
	a = m.M
	bX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	f = c + base.I32_trunc_sat_f64_u(bX)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(q)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aO)
	aP = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694291983424815104
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if W != 0 {
		goto F
	}
	aQ = Fn10115(m, 868048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aQ)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	bz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	Fn9394(m, b+432, b+80, 2580648, b+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
G:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	Fn9876(m, b+432, b+48, b+32, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = n
	goto w
n:
	if X == 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	ar = Fn10003(m, b+320)
	a = m.M
	if ar != 0 {
		goto b
	}
	goto d
o:
	i = base.I32_trunc_sat_f64_u(bN)
	goto p
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn9162(m, b+432, b+304, 592976, 5900784)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
u:
	k = base.I32_trunc_sat_f64_u(bR)
	goto v
e:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bK != 0 {
		goto H
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto b
	}
H:
	Fn10117(m)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	Fn9116(m, b+432, b+160)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
x:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	Fn9207(m, b+432, b+192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+440))
	D = *(*float64)(unsafe.Add(a, uint32(b)+432))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+528))
	u = c + base.I32_trunc_sat_f64_u(bU)
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aD) < 3 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aE) <= 2 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+aF)+16))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
h:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(ae+-1) {
		goto J
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+400))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		r = D
		n = e
		q = A
		goto f
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(I)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	bj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	Fn9424(m, b+432, b+144, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+440))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+432))
	C = bT
	z = bk
	goto k
y:
	if g&4398046511104 == 0 {
		goto K
	}
	L = b + 432
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aj = bS
	y = bi
L:
	if base.I32_wrap_i64(y) != 0 {
		C = aj
		z = y
		goto k
	}
	goto c
K:
	aj = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	y = int64(uint64(g)>>43) & 255
	goto L
g:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	goto h
I:
	if h&4398046511104 != 0 {
		N = b + 400
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
J:
	if ae == 0 {
		r = D
		n = e
		q = A
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	aG = Fn10003(m, b+176)
	a = m.M
	if aG != 0 {
		goto e
	}
	r = D
	n = e
	q = A
	goto f
z:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	o = aH
	goto A
l:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	Fn9162(m, b+432, b+128, 592976, 5901000)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	R = b + 432
	B = bs
	goto B
C:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	p = aL
	goto D
m:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	Fn9162(m, b+432, b+96, 222304, 5901144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(W)
	goto G
}
func Fn1763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, C, c, l, ai, n, t, aj, D, E, F, ak, al int32
	var am, o, an, ao, ap, aq, ar, G, g, H, u, as, at, au, I, av int32
	var aw, ax, ay, J, p, az, q, v, aA, K, L, N, aB, O, P, h int32
	var Q, w, aC, aD, aE, R, aF, aG, aH, aI, aJ, aK int32
	var e, aL, aM, aN, aO, S, T, aP, aQ, U, aR, aS, aT, aU, aV, x int64
	var aW, aX, aY, aZ, i, a0, y, V, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, k, bf, bg, bh, bi, W, bj, j, bk, z int64
	var X, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, r int64
	var s, bz, bA, bB, bC, bD, bE, bF, Y, bG, bH, bI, bJ int64
	var bK, bL, Z, aa, d, bM, bN, A, bO, bP, ab, bQ, f, bR, bS, bT float64
	var bU, ac, bV, B, ad, ae float64
	_ = an
	af = m.G0
	b = af - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+576)) < 131073 {
		goto i
	}
	Fn8678(m, b+576)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto t
	}
	l = C
u:
	if l == 0 {
		n = C
		goto v
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ai
v:
	if n == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[17])))
	if int32(uint32(t)>>16) != n {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	D = c + aj
	E = t & 65535
	F = E << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aM
	bL = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bL
w:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	Fn9900(m, b+560, b+400, b+384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(U+-1) {
		goto x
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto k
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
y:
	m.G0 = b + 2640
	return
a:
	return
t:
	l = base.I32_trunc_sat_f64_u(bK)
	goto u
j:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	Fn9162(m, b+2624, b+416, 450064, 3987312)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+568))
	an = base.B2i32(o != 72)
	d = float64(0)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = d
	if o != 72 {
		goto A
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ao = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bM))))
	x = 1
	A = base.F64_convert_i32_u(ao)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = x
	if x != 1 {
		goto C
	}
	if base.F64_lt(d, A) == 0 {
		goto b
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = d
	if o != 72 {
		goto E
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	g = base.I32_trunc_sat_f64_u(d)
F:
	if 2147483646 < uint32(g) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto m
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+560))
	H = base.I32_trunc_sat_f64_u(bO)
	u = c + H
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(as) <= uint32(g) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(at) <= uint32(g) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+au+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	k = 1
	f = base.F64_reinterpret_i64(i)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = f
	J = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto H
	}
	p = J
I:
	if p == 0 {
		q = J
		goto J
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = az
J:
	if q == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+3987384+q<<2&28)))
	if int32(uint32(v)>>16) != q {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	K = c + aA
	L = v & 65535
	N = L << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bg
	bS = *(*float64)(unsafe.Add(a, uint32(K+N+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bS
K:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	O = base.I32_wrap_i64(W)
	if O != 72 {
		goto L
	}
	if k != 1 {
		goto g
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(f)
M:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Q = base.I32_trunc_sat_f64_u(bT)
	w = c + Q
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aC) <= uint32(h) {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aD) <= uint32(h) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+aE+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto N
	}
	r = 1
	B = base.F64_reinterpret_i64(j)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = B
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	bD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	Fn9876(m, b+448, b+64, b+48, b+32, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(Y+-1) {
		goto O
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto h
	}
s:
	d = base.F64_add(d, float64(1))
	goto z
x:
	if U == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	am = Fn10003(m, b+368)
	a = m.M
	if am == 0 {
		goto b
	}
	goto k
A:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	Fn9872(m, b+2624, b+352)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	x = aV
	A = bN
	goto B
C:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	aq = Fn10149(m, b+336, b+320)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto b
	}
	goto D
e:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	k = be
	f = bQ
	goto n
E:
	if o&-129 != 67 {
		goto P
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	Fn9060(m, b+2624, b+272, b+256)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Q
	}
	G = 0
R:
	g = G
	goto F
Q:
	G = -1
	goto R
m:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	Fn9878(m, b+2624, b+240, b+224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(H)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	Fn9424(m, b+2624, b+208, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
G:
	if i&4398046511104 == 0 {
		goto S
	}
	I = b + 2624
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	y = a0
	ab = bP
T:
	if base.I32_wrap_i64(y) != 0 {
		k = y
		f = ab
		goto n
	}
	goto c
S:
	y = int64(uint64(i)>>43) & 255
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto T
P:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	Fn9878(m, b+2624, b+304, b+288)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
H:
	p = base.I32_trunc_sat_f64_u(bR)
	goto I
o:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	Fn9162(m, b+2624, b+192, 448304, 3987384)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto K
f:
	by = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	r = by
	B = bV
	goto r
g:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	Fn9878(m, b+2624, b+144, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
L:
	if O&-129 != 67 {
		goto g
	}
	if k != 1 {
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	Fn9060(m, b+2624, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto U
	}
	P = 0
V:
	h = P
	goto M
U:
	P = -1
	goto V
q:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	Fn9878(m, b+2624, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(Q)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	bl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	Fn9424(m, b+2624, b+80, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto f
N:
	if j&4398046511104 == 0 {
		goto W
	}
	R = b + 2624
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	z = bk
	ac = bU
X:
	if base.I32_wrap_i64(z) != 0 {
		r = z
		B = ac
		goto r
	}
	goto d
W:
	z = int64(uint64(j)>>43) & 255
	ac = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto X
h:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto y
O:
	if Y == 0 {
		goto s
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	aK = Fn10003(m, b)
	a = m.M
	if aK == 0 {
		goto s
	}
	goto h
	goto h
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, e, h, c, af, ag, ah, i, ai, aj int32
	var ak, j, al, am, an, k, l, ao, ap, aq, ar, n, o, as, at, au int32
	var av, aw, p, ax, ay, az, q, aA, aB, aC, aD, aE, r, aF, aG, aH int32
	var aI int32
	var d, s, aJ, aK, t, u, aL, aM, aN, aO, v, aP, aQ, w, x, aR int64
	var aS, y, z, aT, aU, A, B, aV, aW, C, D, aX, aY, E, F, aZ int64
	var a0, G, H, a1, a2, I, J, a3, a4, K, L, a5, a6, N, O, a7 int64
	var a8, P, a9, ba, bb, bc, Q, bd, be, R, S, T, bf, f, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, U, V, bu, bv int64
	var W, X, bw, bx, g, Y, by float64
	Z = m.G0
	b = Z - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+896)) < 131073 {
		goto f
	}
	Fn8678(m, b+896)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(s+-1) {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto e
	}
h:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aO
	Fn10157(m, b+880, b+560, 97528, 2662656)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+880))
	c = h + base.I32_trunc_sat_f64_u(bw)
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	switch af + -11 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 12:
		goto n
	}
a:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == 0 {
		goto o
	}
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 2944
	return
c:
	return
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto p
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
g:
	if s == 0 {
		goto e
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	ac = Fn10003(m, b+576)
	a = m.M
	if ac != 0 {
		goto h
	}
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(S == 0) == 0 {
		goto q
	}
	g = float64(1)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = g
	Y = float64(0)
	if base.F64_gt(g, Y)|base.F64_lt(g, Y) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	r = h + l1
	by = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = by
	T = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	bf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	Fn10157(m, b+832, b+160, 6328, 2662800)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	bg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	Fn9876(m, b+608, b+144, b+128, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bn
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto d
u:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	bd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	R = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	aE = Fn10130(m, b+256, b+240)
	a = m.M
	if aE == 0 {
		goto a
	}
	goto b
v:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	P = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	aB = Fn10130(m, b+512, b+496)
	a = m.M
	if aB == 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	Fn10157(m, b+864, b+480, 98312, 2662728)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	aD = Fn10129(m, b+464, 102240, 13)
	a = m.M
	if aD != 0 {
		goto b
	}
	goto a
n:
	if e != 195 {
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = ay
x:
	if q != 65 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	N = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aA = Fn10130(m, b+544, b+528)
	a = m.M
	if aA == 0 {
		goto a
	}
	goto b
i:
	if e != 195 {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = av
z:
	switch p&65535 + -78 {
	case 0:
		goto A
	default:
		goto a
	case 2:
		goto v
	}
k:
	if e != 195 {
		goto B
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aq
C:
	o = n & 65535
	switch o + -66 {
	case 0:
		goto D
	case 1:
		goto a
	case 2:
		goto E
	default:
	}
	if o != 78 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	aX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	E = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	as = Fn10130(m, b+352, b+336)
	a = m.M
	if as == 0 {
		goto a
	}
	goto b
j:
	if e != 195 {
		goto F
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = am
G:
	l = k & 65535
	switch l + -82 {
	case 0:
		goto H
	case 1:
		goto u
	default:
	}
	if l != 66 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	aV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	C = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	ap = Fn10130(m, b+320, b+304)
	a = m.M
	if ap == 0 {
		goto a
	}
	goto b
l:
	if e != 195 {
		goto I
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = aj
J:
	if j != 70 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	aR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	y = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	al = Fn10130(m, b+224, b+208)
	a = m.M
	if al == 0 {
		goto a
	}
	goto b
m:
	if e != 195 {
		goto K
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = ag
L:
	if i != 70 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	w = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	ai = Fn10130(m, b+192, b+176)
	a = m.M
	if ai == 0 {
		goto a
	}
	goto b
K:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = ah
	goto L
I:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = ak
	goto J
F:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = an
	goto G
H:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	aT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	A = 4681763941779505152
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	ao = Fn10130(m, b+288, b+272)
	a = m.M
	if ao == 0 {
		goto a
	}
	goto b
B:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = ar
	goto C
E:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	I = 4681583072116736000
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	au = Fn10130(m, b+416, b+400)
	a = m.M
	if au == 0 {
		goto a
	}
	goto b
D:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	G = 4681517101419069440
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	at = Fn10130(m, b+384, b+368)
	a = m.M
	if at == 0 {
		goto a
	}
	goto b
y:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aw
	goto z
A:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	K = 4681767240314388480
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	ax = Fn10130(m, b+448, b+432)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto b
w:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = az
	goto x
q:
	bx = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(S == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bx) == 0))
	goto r
t:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn1985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, af, ag, c, l, f, ah, u, ai, aj, ak, v, n, w int32
	var d, x, al, am, y, an, ao, o, ap, aq, ar, z, as, k, A, at int32
	var au, av, aw, ax, ay, az, aA, B, aB, aC, aD, aE, C, aF, D, E int32
	var aG, aH, aI, F, aJ, aK, aL int32
	var e, G, aM, H, I, aN, aO, aP, aQ, g, aR, p, J, aS, aT, q int64
	var aU, aV, r, h, K, L, aW, aX, i, aY, aZ, a0, a1, a2, a3, N int64
	var a4, a5, a6, a7, O, P, Q, R, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, S, bh, bi, bj, bk, bl, bm, bn, T, bo, bp, U, bq, br, bs int64
	var bt, bu, V, bv, W, X, Y, bw, bx, by, bz, bA, bB, Z int64
	var bC, bD, bE, aa, bF, s, t, bG, ab, ac, j, bH, bI, bJ, bK, bL float64
	var bM, bN, bO, bP, bQ float64
	ad = m.G0
	b = ad - 2736
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+672)) < 131073 {
		goto g
	}
	Fn8678(m, b+672)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	ag = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10114(m, l1, 1)
	a = m.M
	f = c + l
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	u = c + ah
	bC = *(*float64)(unsafe.Add(a, uint32(u)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bC
	G = int64(*(*uint8)(unsafe.Add(a, uint32(u)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	Fn10157(m, b+640, b+368, 142104, 5449128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	bD = *(*float64)(unsafe.Add(a, uint32(b)+640))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+648)))
	if I == 72 {
		goto j
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	Fn9115(m, b+624, b+352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	Fn10116(m, b+336)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	v = base.I32_trunc_sat_f64_u(bD)
	n = c + v
	w = b + 464
	d = ag
k:
	if I != 72 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x <= d {
		goto c
	}
	if uint32(x) <= uint32(d) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(al) <= uint32(d) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+am+d<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	q = 1
	s = base.F64_reinterpret_i64(g)
h:
	k = d + 1
	i = q
	j = s
d:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = j
	A = base.I32_wrap_i64(i)
	if uint32(A) < 3 {
		goto n
	}
	Fn10056(m, l)
	a = m.M
n:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	Fn10157(m, b+2720, b+256, 97168, 5449200)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if au != 7 {
		goto o
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto p
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	Fn10157(m, b+560, b+240, 97168, 5449272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+av)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	Fn1984(m, b+2720, ax, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	N = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = bI
	if N&4294967167 != 67 {
		goto q
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
r:
	O = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	*(*int64)(unsafe.Add(a, uint32(w))) = O
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4694362146010562560
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	Fn10143(m, b+576, 3, b+448)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	B = c + aA
	R = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	bJ = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bJ
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn10157(m, b+2720, b+192, 711600, 5449344)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bK
	bc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bc&4294967167 != 67 {
		goto t
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = be
i:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4694362283449516032
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	Fn10143(m, b+544, 3, b+400)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	Fn9870(m, b+2720, b+160, b+144, b+128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	C = c + aE
	T = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	bM = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	Fn10157(m, b+2720, b+112, 711616, 5449416)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bN
	D = Fn10114(m, l, 1)
	a = m.M
	E = c + D
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = j
	aG = Fn10113(m, ak+7292, D)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aG)
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	Fn9870(m, b+2720, b+96, b+80, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	F = c + aI
	V = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	bO = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	Fn10157(m, b+2720, b+48, 711600, 5449776)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bP
	W = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	Fn9870(m, b+2720, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		d = k
		goto k
	}
a:
	return
c:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bz != 0 {
		goto u
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(bQ) == 0 {
		goto v
	}
u:
	Fn10117(m)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	Fn9116(m, b+2720, b+288)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
v:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2736
	return
l:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	Fn9207(m, b+2720, b+320)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+624))
	o = c + base.I32_trunc_sat_f64_u(bG)
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ap) < 3 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aq) <= 2 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+ar)+16))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(L+-1) {
		goto x
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		k = d
		i = r
		j = t
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(v)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	Fn9424(m, b+2720, b+272, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	q = aT
	s = bF
	goto h
m:
	if g&4398046511104 == 0 {
		goto y
	}
	y = b + 2720
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	p = aR
	aa = bE
z:
	if base.I32_wrap_i64(p) != 0 {
		q = p
		s = aa
		goto h
	}
	goto b
y:
	p = int64(uint64(g)>>43) & 255
	aa = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto z
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	goto f
w:
	if h&4398046511104 != 0 {
		z = b + 512
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
x:
	if L == 0 {
		k = d
		i = r
		j = t
		goto d
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	as = Fn10003(m, b+304)
	a = m.M
	if as != 0 {
		goto c
	}
	k = d
	i = r
	j = t
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 4663679724281659392
	goto s
q:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	Fn9072(m, b+496, b+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto r
t:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	Fn9072(m, b+2720, b+176)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, N, l, O, P, Q, n, R, o, S, T, U, V int32
	var e, g, p, W, X, Y, Z, aa, ab, q, ac, ad, ae, af, ag, r int32
	var ah, ai, f, h, aj, ak int32
	var c, al, am, i, an, ao, s, t, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, u, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, v, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, w, x, a2, a3, a4, a5, a6, a7, j, k, a8, a9, ba, y, bb int64
	var bc, bd, be, bf, bg, z, d, A, B, C, D, bh, bi, bj, bk, bl int64
	var bm, E, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB int64
	var bC, bD, F, G, bE, H, I float64
	J = m.G0
	b = J - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+912)) < 131073 {
		goto e
	}
	Fn8678(m, b+912)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	c = 0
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
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	Fn8719(m, b+768, b+624)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto m
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i == 0 {
		goto f
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = base.I32_trunc_sat_f64_u(bD)
	if i != 7 {
		goto n
	}
	if l == 0 {
		goto f
	}
n:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = Fn10113(m, P+1289, O)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(Q)
	Fn9120(m, b+880, 2)
	a = m.M
	n = base.I32_wrap_i64(i)
	if n == 81 {
		goto o
	}
	if n != 72 {
		goto p
	}
	R = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(o+l)+12))
	if S == R {
		goto q
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	Fn10157(m, b+832, b+272, 221528, 2952960)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	at = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	Fn9876(m, b+848, b+256, b+240, b+224, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
r:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aH
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak == 0 {
		goto s
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2960
	return
a:
	return
h:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	goto g
c:
	r = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	f = Fn10049(m, ai, 72)
	a = m.M
	h = ah + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	bj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	Fn10109(m, f, r, b+368)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	Fn10109(m, f, 1, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(f)
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn8959(m, b+816, b+336, b+320, b+304, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto i
	}
	q = base.I32_wrap_i64(j)
	if base.B2i32(2 < uint32(q&-5))&base.B2i32(q&-129 != 67) != 0 {
		goto i
	}
	if j != 7 {
		goto j
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bE) != 0 {
		goto j
	}
i:
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	if 1 < uint64(k+-1) {
		goto t
	}
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto d
	}
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad == 0 {
		goto u
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	Fn10004(m, l0, b+512, b+496)
	a = m.M
	goto b
p:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn10157(m, b+800, b+96, 221528, 6195840)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn9876(m, b+864, b+80, b+64, b+48, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
o:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	Fn8778(m, b+736, b+480)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(v+-1) {
		goto v
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+736))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto l
	}
	goto c
q:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	e = Fn10049(m, V, 72)
	a = m.M
	g = o + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	av = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn10109(m, e, p, b+192)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	Fn10109(m, e, 1, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(e)
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn9194(m, b+848, b+160, b+144, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto r
l:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	Fn10157(m, b+784, b+448, 221528, 6195768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	Fn9876(m, b+816, b+432, b+416, b+400, b+384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto h
v:
	if v == 0 {
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	X = Fn10003(m, b+464)
	a = m.M
	if X == 0 {
		goto c
	}
	goto l
j:
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	B = 4686852206714945536
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	D = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	Fn9118(m, b+704, b+608, b+592, b+576, b+560)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bi
	Fn10015(m, b+544)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = y
	goto k
t:
	if k == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	ac = Fn10003(m, b+528)
	a = m.M
	if ac != 0 {
		goto k
	}
	goto d
u:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b
s:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	goto b
}
func Fn2512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, L, f, k, d, e, l, n, N, O, P, Q, o, R int32
	var S, T, U, V, W, X, Y, Z, aa, p, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var c, q, r, ar, as, at, g, au, av, aw, ax, s, t, ay, az, aA int64
	var aB, i, aC, u, aD, aE, aF, aG, aH, aI, aJ, v, w, x, y, aK int64
	var aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, aV, aW, aX, z, A int64
	var aY, aZ, B, C, a0, a1, a2, a3, a4, a5, a6, a7, D, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, j, bs, E, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, F, G, bG, bH, bI, H, I, bJ float64
	J = m.G0
	b = J - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+752)) < 131073 {
		goto d
	}
	Fn8678(m, b+752)
	a = m.M
	L = m.ExcPending
	if L != 0 {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	k = 3
	d = Fn10114(m, l1, k)
	a = m.M
	e = f + d
	bC = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bC
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(k) {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	bD = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bD
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l)
	n = f + l
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	bE = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	Fn10157(m, b+688, b+544, 317152, 3664176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	au = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	Fn9870(m, b+736, b+528, b+512, b+496)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bF
	s = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
b:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	Fn10157(m, b+592, b+288, 310128, 3664752)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	Fn9880(m, b+704, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if p == 81 {
		goto o
	}
	if p != 72 {
		goto p
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ab = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bI))+12))
	if ab == 0 {
		goto q
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn10157(m, b+592, b+160, 317672, 3664824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	Fn9881(m, b+672, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a5
f:
	j = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	if j == 0 {
		goto g
	}
	if j != 7 {
		goto s
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto g
	}
s:
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = Fn10113(m, am+2533, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(an)
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn9892(m, b+592, b+48, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto t
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn10004(m, l0, b+16, b)
	a = m.M
u:
	m.G0 = b + 2800
	return
a:
	return
h:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	goto f
c:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	Fn9054(m, b+640, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto h
i:
	Fn10017(m, 42, 97192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	Fn10157(m, b+720, b+464, 310128, 3664248)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aC
	if i == 0 {
		goto i
	}
	if i != 7 {
		goto v
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto i
	}
v:
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	R = Fn10113(m, o+2531, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(R)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	aD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	Fn9892(m, b+592, b+448, b+432)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	Fn9551(m, b+592, b+416)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	U = Fn10113(m, o+2532, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(U)
	bH = *(*float64)(unsafe.Add(a, uint32(b)+720))
	V = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bH))+12))
	if V == 0 {
		goto w
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	Fn10157(m, b+656, b+400, 167048, 3664680)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	Fn9870(m, b+592, b+384, b+368, b+352)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	goto b
n:
	if t == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	P = Fn10003(m, b+480)
	a = m.M
	if P == 0 {
		goto b
	}
	goto e
w:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	Fn9190(m, b+592, b+336, b+320, b+304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aV
	goto b
p:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	Fn10157(m, b+640, b+96, 317672, 6211536)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	Fn9881(m, b+592, b+80, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bn
	goto f
o:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	Fn8778(m, b+560, b+256)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(D+-1) {
		goto x
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+560))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto j
	}
	goto c
q:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	Fn9073(m, b+672, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
j:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	Fn10157(m, b+624, b+224, 317672, 6211464)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	Fn9881(m, b+640, b+208, b+192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
x:
	if D == 0 {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	af = Fn10003(m, b+240)
	a = m.M
	if af == 0 {
		goto c
	}
	goto j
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
t:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	goto u
}
func Fn3463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, X, p, d, Y, e, c, Z, q, g, aa, r, ab int32
	var ac, ad, ae, af, ag, s, t, ah, u, v, ai, w, x, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var f, ay, az, y, aA, aB, aC, z, A, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, B, h, aL, C, i, aM, D, E, j, aN, F, l, aO, aP, aQ int64
	var n, aR, aS, aT, o, aU, aV, aW, G, aX, aY, H, aZ, a0, I, a1 int64
	var a2, J, a3, a4, K, a5, a6, L, a7, a8, N, a9, ba, O, bb, bc int64
	var P, Q, k, R, S, T int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs float64
	var bt, bu, bv float64
	_ = X
	U = m.G0
	b = U - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	X = 0
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	d = Fn10114(m, l1, 15)
	a = m.M
	Y = Fn10113(m, p+2525, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	Z = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(Y)
	Fn10056(m, d)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	q = 2
	Fn9120(m, b+592, q)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+592))
	g = e + base.I32_trunc_sat_f64_u(bd)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aa)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if r != 0 {
		goto d
	}
	ab = Fn10115(m, 316544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ab)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	Fn9394(m, b+512, b+400, 2227128, b+384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	Fn9304(m, b+512, b+368, b+352, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn10113(m, p+2524, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af == 0 {
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	Fn9166(m, b+608, b+320, 6328, b+304, 3663312, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(s)
	t = e + s
	B = int64(*(*uint8)(unsafe.Add(a, uint32(t)+576)))
	be = *(*float64)(unsafe.Add(a, uint32(t)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = be
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	Fn9881(m, b+560, b+288, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(u)
	v = e + u
	C = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1568)))
	bf = *(*float64)(unsafe.Add(a, uint32(v)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	Fn9881(m, b+512, b+256, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+512))
	D = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = bg
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(w)
	x = e + w
	E = int64(*(*uint8)(unsafe.Add(a, uint32(x)+1584)))
	bh = *(*float64)(unsafe.Add(a, uint32(x)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	Fn9881(m, b+512, b+224, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+512))
	F = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = bi
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto i
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto c
	}
i:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	Fn10157(m, b+512, b+192, 98880, 3663384)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	bk = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = bk
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn10157(m, b+512, b+176, 102664, 3663456)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aU
	bl = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bl
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn10157(m, b+512, b+160, 103912, 3663528)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+512))
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = bm
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	Fn10157(m, b+512, b+144, 104176, 3663600)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+512))
	H = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bn
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn10157(m, b+512, b+128, 105264, 3663672)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+512))
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bo
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	Fn10157(m, b+512, b+112, 105848, 3663744)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = bp
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	Fn10157(m, b+512, b+96, 106728, 3663816)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+512))
	K = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bq
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn10157(m, b+512, b+80, 107328, 3663888)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+512))
	L = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = br
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	Fn10157(m, b+512, b+64, 107440, 3663960)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+512))
	N = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bs
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn10157(m, b+512, b+48, 217368, 3664032)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+512))
	O = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bt
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn10157(m, b+512, b+32, 217536, 3664104)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+512))
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bu
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	Q = 4689192792092573696
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9329(m, b+512, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+512))
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bv
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2672
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, aC, aD, x, c, d, aE, e, r, aF, y, z, A, aG, aH int32
	var aI, B, f, aJ, g, s, aK, C, D, E, aL, aM, aN, aO, F, h int32
	var aP, i, t, aQ, G, H, I, aR, aS, J, j, aT, k, u, aU, K int32
	var L, N, aV, aW, aX, O, l, aY, n, v, aZ, P, Q, R, a0, a1 int32
	var S, o, a2, p, w, a3, T, U, V, a4, a5 int32
	var q, a6, a7, a8, a9, W, X, ba, bb, Y, bc, bd, be, bf, bg, bh int64
	var Z, aa, ab, ac, bi, bj, ad, ae, bk, bl, af, bm, bn, bo, bp, bq int64
	var br, ag, ah, ai, aj, bs, bt, bu, bv, bw, bx, ak, al, by, bz, am int64
	var bA, bB, bC, bD, bE, bF, an, ao, ap, aq, ar, as, bG, bH, bI, bJ int64
	var bK, bL, at, au, bM, bN int64
	var bO, bP, av, aw, bQ, bR, ax, ay, bS, bT, bU, bV, az, aA, bW, bX float64
	var bY, bZ float64
	aB = m.G0
	b = aB - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto q
	}
	d = x
r:
	if d == 0 {
		e = x
		goto s
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aE
s:
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(r)>>16) != e {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + aF
	z = r & 65535
	A = z << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	bP = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bP
t:
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	Fn9881(m, b+544, b+400, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(Y+-1) {
		goto u
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto e
	}
f:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	ae = 4635118810238550016
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	Fn9906(m, b+512, b+288, b+272)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(af+-1) {
		goto v
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto g
	}
h:
	J = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bu == 7 {
		goto w
	}
	j = J
x:
	if j == 0 {
		k = J
		goto y
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aT
y:
	if k == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[20])))
	if int32(uint32(u)>>16) != k {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aU
	L = u & 65535
	N = L << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bV = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bV
z:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn9881(m, b+464, b+160, b+144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(am+-1) {
		goto A
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto j
	}
k:
	S = 0
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto B
	}
	o = S
C:
	if o == 0 {
		p = S
		goto D
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a2
D:
	if p == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[21])))
	if int32(uint32(w)>>16) != p {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	T = c + a3
	U = w & 65535
	V = U << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bJ
	bZ = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bZ
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	Fn9881(m, l0, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
b:
	m.G0 = b + 2672
	return
a:
	return
q:
	d = base.I32_trunc_sat_f64_u(bO)
	goto r
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	Fn9162(m, b+560, b+416, 307352, 3530688)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto t
e:
	B = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if be == 7 {
		goto E
	}
	f = B
F:
	if f == 0 {
		g = B
		goto G
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aJ
G:
	if g == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[22])))
	if int32(uint32(s)>>16) != g {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	C = c + aK
	D = s & 65535
	E = D << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bR = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bR
H:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	ac = 4682213092279451648
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	Fn9870(m, l0, b+336, b+320, b+304)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
u:
	if Y == 0 {
		goto f
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	aI = Fn10003(m, b+368)
	a = m.M
	if aI == 0 {
		goto f
	}
	goto e
E:
	f = base.I32_trunc_sat_f64_u(bQ)
	goto F
n:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn9162(m, b+560, b+352, 306792, 3530760)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto H
g:
	F = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto I
	}
	h = F
J:
	if h == 0 {
		i = F
		goto K
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aP
K:
	if i == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[23])))
	if int32(uint32(t)>>16) != i {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	G = c + aQ
	H = t & 65535
	I = H << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	bT = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bT
L:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	aj = 4682183405465501696
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	Fn9870(m, l0, b+224, b+208, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
v:
	if af == 0 {
		goto h
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	aO = Fn10003(m, b+256)
	a = m.M
	if aO == 0 {
		goto h
	}
	goto g
I:
	h = base.I32_trunc_sat_f64_u(bS)
	goto J
o:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	Fn9162(m, b+560, b+240, 306792, 3530832)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto L
w:
	j = base.I32_trunc_sat_f64_u(bU)
	goto x
i:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	Fn9162(m, b+560, b+176, 307648, 3530904)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto z
j:
	O = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC == 7 {
		goto M
	}
	l = O
N:
	if l == 0 {
		n = O
		goto O
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aY
O:
	if n == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[24])))
	if int32(uint32(v)>>16) != n {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + aZ
	Q = v & 65535
	R = Q << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	bX = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bX
P:
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	aq = 4682183405465501696
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	Fn9876(m, l0, b+96, b+80, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
A:
	if am == 0 {
		goto k
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	aX = Fn10003(m, b+128)
	a = m.M
	if aX == 0 {
		goto k
	}
	goto j
M:
	l = base.I32_trunc_sat_f64_u(bW)
	goto N
p:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	Fn9162(m, b+560, b+112, 306792, 3530976)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto P
B:
	o = base.I32_trunc_sat_f64_u(bY)
	goto C
l:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	Fn9162(m, b+560, b+32, 307320, 3531048)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, aq, ar, w, c, e, as, f, p, at, x, y, z int32
	var au, av, aw, A, g, ax, h, q, ay, B, C, D, az, aA, E, aB int32
	var aC, aD, aE, aF, aG, F, i, aH, j, r, aI, G, H, I, aJ, aK int32
	var J, k, aL, l, s, aM, K, L, N, aN, O, aO, P, n, aP, o int32
	var t, aQ, Q, R, S, aR, T, aS, aT int32
	var d, U, V, aU, aV, W, aW, aX, aY, aZ, a0, a1, X, Y, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, Z, aa, ba, bb, bc, bd, ab, be, bf, bg int64
	var ac, ad, bh, bi, bj, bk, ae, af, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, ag, ah, bx, by, bz, bA, bB, bC, bD, u, ai, aj int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, v, bM, bN, bO, bP, bQ, bR, bS int64
	var ak int64
	var al, am, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 float64
	an = m.G0
	b = an - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	Fn9906(m, b+608, b+496, b+480)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(W+-1) {
		goto j
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+608))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto c
	}
d:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
k:
	m.G0 = b + 2768
	return
a:
	return
c:
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto l
	}
	e = w
m:
	if e == 0 {
		f = w
		goto n
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = as
n:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(p)>>16) != f {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	x = c + at
	y = p & 65535
	z = y << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	bU = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bU
o:
	X = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	Fn9881(m, b+704, b+432, b+416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	Fn9907(m, b+576, b+400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto p
	}
	g = A
q:
	if g == 0 {
		h = A
		goto r
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ax
r:
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(q)>>16) != h {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	B = c + ay
	C = q & 65535
	D = C << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	bW = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bW
s:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	Fn9881(m, b+576, b+368, b+352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = c + l1
	bX = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bX
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bd
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	Fn10157(m, b+656, b+336, 376, 3635160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	Fn8763(m, b+560, b+320)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	ad = 4688377366781624320
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	Fn9218(m, b+640, b+304, b+288, b+272)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ae = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	bl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	Fn9870(m, b+624, b+256, b+240, b+224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aF == 0 {
		goto t
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	Fn9166(m, b+576, b+208, 368, b+192, 3635232, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = 0
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bt == 7 {
		goto u
	}
	i = F
v:
	if i == 0 {
		j = F
		goto w
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aH
w:
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(r)>>16) != j {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + aI
	H = r & 65535
	I = H << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	bZ = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bZ
x:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn9881(m, b+576, b+160, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	J = 0
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto y
	}
	k = J
z:
	if k == 0 {
		l = J
		goto A
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aL
A:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[28])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + aM
	L = s & 65535
	N = L << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	u = bA
	O = K + N + s&65528 + 8
B:
	b1 = *(*float64)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	ai = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	Fn9870(m, b+576, b+112, b+96, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	P = 0
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto C
	}
	n = P
D:
	if n == 0 {
		o = P
		goto E
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aP
E:
	if o == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[29])))
	if int32(uint32(t)>>16) != o {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aQ
	R = t & 65535
	S = R << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	v = bI
	T = Q + S + t&65528 + 8
F:
	b3 = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	bM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto k
j:
	if W == 0 {
		goto d
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	ar = Fn10003(m, b+464)
	a = m.M
	if ar == 0 {
		goto d
	}
	goto c
l:
	e = base.I32_trunc_sat_f64_u(bT)
	goto m
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	Fn9162(m, b+576, b+448, 244960, 3635016)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(bV)
	goto q
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	Fn9162(m, b+576, b+384, 310336, 3635088)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto s
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = base.I32_trunc_sat_f64_u(bY)
	goto v
g:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	Fn9162(m, b+576, b+176, 310336, 3635304)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto x
y:
	k = base.I32_trunc_sat_f64_u(b0)
	goto z
h:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	Fn9162(m, b+576, b+128, 268080, 3635376)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	u = bD
	O = b + 576
	goto B
C:
	n = base.I32_trunc_sat_f64_u(b2)
	goto D
i:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn9162(m, b+576, b+64, 310360, 3635448)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	v = bL
	T = b + 576
	goto F
}
func Fn4382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, d, l, e, O, h, c, g, P, Q, R, S, T int32
	var U, o, i, V, p, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, q, r, ao, s, t, ap, aq, ar, as int32
	var at int32
	var f, au, av, u, aw, ax, ay, v, w, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, x, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, y, aS, aT int64
	var aU, aV, aW, z, aX, aY, aZ, A, a0, a1, a2, a3, a4, B, a5, a6 int64
	var a7, a8, a9, C, ba, bb, bc, bd, be, D, bf, bg, bh, bi, bj, E int64
	var bk, bl, bm, F, j, bn, G, k, bo, H, I, bp, bq, n, br, J int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD float64
	K = m.G0
	b = K - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	d = Fn10114(m, l1, 9)
	a = m.M
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	O = Fn10113(m, e+3044, l)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + h
	g = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(O)
	Fn10056(m, d)
	a = m.M
	P = Fn10113(m, e+3043, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(P)
	Fn10056(m, d)
	a = m.M
	Q = Fn10113(m, e+3051, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(Q)
	Fn10056(m, d)
	a = m.M
	R = Fn10113(m, e+3042, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(R)
	Fn10056(m, d)
	a = m.M
	S = Fn10113(m, e+3046, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(S)
	Fn10056(m, d)
	a = m.M
	T = Fn10113(m, e+3047, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(T)
	Fn10056(m, d)
	a = m.M
	U = Fn10113(m, e+3050, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(U)
	Fn10056(m, d)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	o = 2
	Fn9120(m, b+624, o)
	a = m.M
	bs = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = h + base.I32_trunc_sat_f64_u(bs)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(V)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if p != 0 {
		goto d
	}
	W = Fn10115(m, 444800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(W)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	Fn9394(m, b+528, b+464, 2261976, b+448)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	Fn9304(m, b+528, b+432, b+416, b+400)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn10113(m, e+3049, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	Fn9166(m, b+640, b+384, 97848, b+368, 3841008, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	ac = Fn10113(m, e+3048, d)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ac)
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	Fn9166(m, b+528, b+352, 98552, b+336, 3843024, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
	ae = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if ae == 0 {
		goto g
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	Fn9166(m, b+528, b+320, 98528, b+304, 3843096, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	bt = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bt
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	Fn9166(m, b+528, b+288, 445072, b+272, 3843168, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aW
	ah = Fn10113(m, e+3045, d)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ah)
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	Fn9166(m, b+528, b+256, 445096, b+240, 3845256, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	bu = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bu
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	Fn9166(m, b+528, b+224, 445112, b+208, 3845328, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a4
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	bv = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bv
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn9166(m, b+528, b+192, 445128, b+176, 3845400, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	bw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bw
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn9166(m, b+528, b+160, 445144, b+144, 3845472, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = be
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	bx = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bx
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn9166(m, b+528, b+128, 445160, b+112, 3845544, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	by = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = by
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn9166(m, b+528, b+96, 445176, b+80, 3845616, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	r = h + q
	F = int64(*(*uint8)(unsafe.Add(a, uint32(r)+576)))
	bz = *(*float64)(unsafe.Add(a, uint32(r)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bz
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	Fn9881(m, b+560, b+64, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(s)
	t = h + s
	G = int64(*(*uint8)(unsafe.Add(a, uint32(t)+2000)))
	bA = *(*float64)(unsafe.Add(a, uint32(t)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	Fn9881(m, b+528, b+32, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+528))
	H = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bB
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if I == 0 {
		goto c
	}
	if I != 7 {
		goto i
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bC) == 0 {
		goto c
	}
i:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn10157(m, b+528, b, 104176, 3845688)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	br = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = br
	bD = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = bD
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2704
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, b, aq, ar, B, c, e, as, f, r, at, C, D, E, au, av int32
	var F, g, aw, h, s, ax, G, H, I, ay, az, J, i, aA, j, t int32
	var aB, K, L, N, aC, aD, aE, O, k, aF, l, u, aG, P, Q, R int32
	var aH, aI, aJ, aK, S, n, aL, o, v, aM, T, U, V, aN, aO, aP int32
	var aQ, W, p, aR, q, w, aS, X, Y, Z, aT, aU, aV, aW int32
	var d, aX, aY, aZ, a0, aa, ab, a1, a2, a3, a4, a5, a6, ac, ad, a7 int64
	var a8, a9, ba, bb, bc, bd, be, ae, af, ag, ah, bf, bg, ai, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, x, y, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, aj, ak, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, z, A, al, am, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, an, ao, b1, b2, b3, b4, b5, b6 float64
	ap = m.G0
	b = ap - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto k
	}
	e = B
l:
	if e == 0 {
		f = B
		goto m
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = as
m:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + at
	D = r & 65535
	E = D << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	bW = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bW
n:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	Fn10157(m, b+528, b+384, 262944, 3258240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	F = 0
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto o
	}
	g = F
p:
	if g == 0 {
		h = F
		goto q
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aw
q:
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[32])))
	if int32(uint32(s)>>16) != h {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + ax
	H = s & 65535
	I = H << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	bY = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bY
r:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	Fn9881(m, b+512, b+352, b+336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	J = 0
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto s
	}
	i = J
t:
	if i == 0 {
		j = J
		goto u
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aA
u:
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[33])))
	if int32(uint32(t)>>16) != j {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + aB
	L = t & 65535
	N = L << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bc
	b0 = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b0
v:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	ah = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	Fn9870(m, b+448, b+304, b+288, b+272)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(ai+-1) {
		goto w
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto b
	}
x:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	O = 0
	b1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto y
	}
	k = O
z:
	if k == 0 {
		l = O
		goto A
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aF
A:
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[34])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + aG
	Q = u & 65535
	R = Q << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	b2 = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b2
B:
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn9870(m, b+480, b+224, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aJ == 0 {
		goto C
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	Fn9166(m, b+544, b+176, 165592, b+160, 3258528, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	S = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto D
	}
	n = S
E:
	if n == 0 {
		o = S
		goto F
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aL
F:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[35])))
	if int32(uint32(v)>>16) != o {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + aM
	U = v & 65535
	V = U << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	b4 = *(*float64)(unsafe.Add(a, uint32(T+V+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b4
G:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn9881(m, b+496, b+128, b+112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aP == 0 {
		goto H
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	Fn9166(m, b+464, b+96, 368, b+80, 3258672, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bM
	W = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bN == 7 {
		goto I
	}
	p = W
J:
	if p == 0 {
		q = W
		goto K
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aR
K:
	if q == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[36])))
	if int32(uint32(w)>>16) != q {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	X = c + aS
	Y = w & 65535
	Z = Y << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	b6 = *(*float64)(unsafe.Add(a, uint32(X+Z+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b6
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	al = 4681950309000413184
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
L:
	m.G0 = b + 2624
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bV)
	goto l
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	Fn9162(m, b+560, b+400, 245536, 3258168)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bX)
	goto p
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	Fn9162(m, b+464, b+368, 289032, 3258312)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(bZ)
	goto t
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	Fn9162(m, b+464, b+320, 264544, 3258384)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto v
H:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto L
w:
	if ai == 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	aE = Fn10003(m, b+256)
	a = m.M
	if aE != 0 {
		goto x
	}
	goto b
y:
	k = base.I32_trunc_sat_f64_u(b1)
	goto z
g:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	Fn9162(m, b+464, b+240, 269176, 3258456)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto B
D:
	n = base.I32_trunc_sat_f64_u(b3)
	goto E
h:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	Fn9162(m, b+464, b+144, 289032, 3258600)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto G
I:
	p = base.I32_trunc_sat_f64_u(b5)
	goto J
i:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	Fn9162(m, b+464, b+64, 245008, 3258744)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, av, aw, I, c, e, ax, f, u, ay, J, K, L, az, N int32
	var g, aA, h, v, aB, O, P, Q, aC, aD, aE, aF, R, aG, aH, aI int32
	var S, i, aJ, aK, T, j, aL, k, w, aM, U, V, W, aN, aO, X int32
	var l, aP, n, x, aQ, Y, Z, aa, aR, aS, ab, o, aT, p, y, aU int32
	var ac, ad, ae, aV, aW int32
	var d, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, af, ag, a7, ah, a8 int64
	var a9, ai, ba, bb, bc, bd, be, bf, z, aj, ak, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, A, B, al, q, am, bs, bt, bu, bv int64
	var bw, bx, C, D, an, r, ao, by, bz, bA, bB, bC, bD, E, F, ap int64
	var s, aq, bE, bF, ar int64
	var bG, bH, bI, bJ, bK, G, bL, bM, t, as, H, at, bN, bO, bP, bQ float64
	var bR, bS float64
	au = m.G0
	b = au - 2656
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+592)) < 131073 {
		goto e
	}
	Fn8678(m, b+592)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto o
	}
	e = I
p:
	if e == 0 {
		f = I
		goto q
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ax
q:
	if f == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(u)>>16) != f {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	J = c + ay
	K = u & 65535
	L = K << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aY
	bH = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = bH
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
	N = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto s
	}
	g = N
t:
	if g == 0 {
		h = N
		goto u
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aA
u:
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[38])))
	if int32(uint32(v)>>16) != h {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	O = c + aB
	P = v & 65535
	Q = P << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a4
	bJ = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = bJ
v:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	Fn10157(m, b+544, b+368, 125312, 3035976)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if a7 != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	bK = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_add(bK, float64(1))
x:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aF != 195 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ba != 1 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_ge(G, float64(0)) == 0 {
		goto b
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+576))
	R = c + base.I32_trunc_sat_f64_u(bL)
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(G, base.F64_convert_i32_s(aG)) == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(G))+4)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = bb
	H = base.F64_convert_i32_u(aH)
	at = bM
y:
	if ak != 1 {
		goto z
	}
	if base.F64_eq(H, at) != 0 {
		goto c
	}
z:
	if base.F64_eq(H, float64(61)) != 0 {
		goto h
	}
i:
	ab = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto A
	}
	o = ab
B:
	if o == 0 {
		p = ab
		goto C
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aT
C:
	if p == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[39])))
	if int32(uint32(y)>>16) != p {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ac = c + aU
	ad = y & 65535
	ae = ad << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bB
	bS = *(*float64)(unsafe.Add(a, uint32(ac+ae+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = bS
k:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	ap = 4632655904192331776
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn9876(m, b+2640, b+128, b+112, b+96, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 2656
	return
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(bG)
	goto p
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	Fn9162(m, b+2640, b+400, 45304, 3035832)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto r
s:
	g = base.I32_trunc_sat_f64_u(bI)
	goto t
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	Fn9162(m, b+2640, b+384, 245536, 3035904)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto v
w:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	Fn9558(m, b+528, b+352, b+336)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto x
c:
	X = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bu == 7 {
		goto D
	}
	l = X
E:
	if l == 0 {
		n = X
		goto F
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aP
F:
	if n == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[40])))
	if int32(uint32(x)>>16) != n {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Y = c + aQ
	Z = x & 65535
	aa = Z << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bv
	bQ = *(*float64)(unsafe.Add(a, uint32(Y+aa+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = bQ
G:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	an = 4629981891913580544
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	ao = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	Fn9876(m, b+2640, b+208, b+192, b+176, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
h:
	T = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto H
	}
	j = T
I:
	if j == 0 {
		k = T
		goto J
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aL
J:
	if k == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[41])))
	if int32(uint32(w)>>16) != k {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	U = c + aM
	V = w & 65535
	W = V << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bp
	bO = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = bO
K:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	al = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	am = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn9876(m, b+2640, b+48, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto l
L:
	S = base.I32_wrap_i64(aj)
	i = base.I32_wrap_i64(z)
	if i&-129 != 67 {
		goto M
	}
	if S&-129 == 67 {
		goto N
	}
M:
	if i != S {
		goto d
	}
	if i != 4 {
		goto O
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	aJ = Fn10146(m, b+288, b+272)
	a = m.M
	if aJ == 0 {
		goto c
	}
d:
	if i != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(t) != 61 {
		goto i
	}
	goto h
b:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	Fn9869(m, b+2640, b+320, b+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	z = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	if z != 1 {
		goto L
	}
	ak = aj
	H = t
	at = as
	goto y
O:
	if base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(as) {
		goto c
	}
	goto d
N:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	aK = Fn10130(m, b+256, b+240)
	a = m.M
	if aK == 0 {
		goto d
	}
	goto c
H:
	j = base.I32_trunc_sat_f64_u(bN)
	goto I
n:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn9162(m, b+2640, b+64, 265416, 3036120)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto K
D:
	l = base.I32_trunc_sat_f64_u(bP)
	goto E
m:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	Fn9162(m, b+2640, b+224, 265416, 3036048)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto G
A:
	o = base.I32_trunc_sat_f64_u(bR)
	goto B
j:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	Fn9162(m, b+2640, b+144, 265416, 3036192)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, o, c, V, W, X, Y, Z, aa, ab, t, h, ac int32
	var ad, u, ae, af, g, ag, p, ah, ai, q, aj, ak, al, am, an, ao int32
	var ap int32
	var d, v, w, aq, ar, as, at, au, av, aw, ax, x, ay, az, aA, aB int64
	var r, aC, aD, aE, aF, y, z, i, aG, aH, aI, aJ, A, B, aK, aL int64
	var aM, f, aN, aO, C, aP, aQ, aR, j, D, E, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, e, a0, a1, a2, a3, a4, a5, F, a6, a7, G, k, H int64
	var I, J, a8, a9, ba, bb, K, L, bc, l, bd, be, bf, N, O, bg int64
	var bh, bi, bj, bk, bl int64
	var n, bm, bn, bo, P, bp, bq, br, s, bs, Q, R, bt, bu, bv, bw float64
	_, _ = ab, ak
	S = m.G0
	b = S - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+976)) < 131073 {
		goto f
	}
	Fn8678(m, b+976)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	bm = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	bn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	Fn9876(m, b+880, b+624, b+608, b+592, b+576)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	Fn9900(m, b+960, b+560, b+544)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if x == 0 {
		goto c
	}
	if x != 7 {
		goto h
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto c
	}
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	Fn10157(m, b+864, b+528, 183536, 6164232)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	Fn10157(m, b+784, b+512, 111736, 6164304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if r == 0 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if r != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = P
j:
	bp = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bp
	aE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aF
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	bq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	aG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	Fn9876(m, b+784, b+496, b+480, b+464, b+448)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	aK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	Fn9900(m, b+848, b+432, b+416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = n
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aM
	br = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = br
	s = *(*float64)(unsafe.Add(a, uint32(b)+848))
	f = *(*int64)(unsafe.Add(a, uint32(b)+856))
	ab = base.B2i32(f == 0)
	if f == 0 {
		goto k
	}
	t = b + 848
	if f != 7 {
		g = t
		goto d
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		g = t
		goto d
	}
k:
	Fn9120(m, b+784, 2)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aO
	bs = *(*float64)(unsafe.Add(a, uint32(b)+880))
	h = o + base.I32_trunc_sat_f64_u(bs)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693975942551306240
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ad)
	u = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	if u != 0 {
		goto l
	}
	ae = Fn10115(m, 898704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ae)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	Fn9394(m, b+784, b+400, 2616648, b+384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = b + 880
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	D = *(*int64)(unsafe.Add(a, uint32(g)))
	E = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	aS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	Fn9876(m, b+832, b+368, b+352, b+336, b+320)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	p = base.I32_trunc_sat_f64_u(s)
	if f != 7 {
		q = p
		goto g
	}
	if p != 0 {
		q = p
		goto g
	}
m:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	Fn10157(m, b+928, b+304, 139696, 6164376)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	ai = Fn10129(m, b+288, 666912, 4)
	a = m.M
	if ai != 0 {
		goto e
	}
	if f == 0 {
		goto b
	}
	q = base.I32_trunc_sat_f64_u(s)
g:
	if f != 7 {
		goto n
	}
	if q == 0 {
		goto b
	}
n:
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = Fn10113(m, aj+8375, l1)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn4628(m, b+720, b+272, l1, b+256, b+240, b+224, b+208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(F+-1) {
		goto o
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+720))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto b
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	bv = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bv
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	bw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	bc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	Fn9876(m, b+784, b+96, b+80, b+64, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	bg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn9901(m, b+784, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
		bl = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bl
		m.G0 = b + 3024
		return
	}
a:
	return
c:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aD
	goto j
l:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(u)
	g = b + 880
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	bt = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bt
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	bu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn9933(m, b+784, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	if F == 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	am = Fn10003(m, b+192)
	a = m.M
	if am != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn5013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, T, o, d, g, U, h, l, V, p, q, r, W, X int32
	var Y, Z, aa, ab, ac, ad, s, ae, af, ag, t, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, u, e, as, v, at, au, i, av, aw, w int32
	var ax, ay, f int32
	var c, az, aA, aB, aC, aD, aE, x, y, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, z, aZ, a0 int64
	var n, A, B, a1, a2, a3, a4, a5, a6, j, a7, a8, a9, ba, bb, bc int64
	var C, bd, be, D, E, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, F, bt, k, bu, bv, bw, bx, G, H, I, by, bz, bA int64
	var bB, bC, J, bD, bE, bF, bG, bH int64
	var bI, bJ, K, L, bK, N, O, bL, P, Q, bM, bN float64
	R = m.G0
	b = R - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+816)) < 131073 {
		goto f
	}
	Fn8678(m, b+816)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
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
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto k
	}
	g = o
l:
	if g == 0 {
		h = o
		goto m
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = U
m:
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[51])))
	if int32(uint32(l)>>16) != h {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	p = d + V
	q = l & 65535
	r = q << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aC
	bJ = *(*float64)(unsafe.Add(a, uint32(p+r+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bJ
n:
	x = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	Fn9876(m, b+672, b+560, b+544, b+528, b+512)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	Fn10157(m, b+800, b+496, 3152, 6006120)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	Fn10157(m, b+784, b+480, 139696, 6006192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aQ
	aa = Fn10129(m, b+464, 602312, 11)
	a = m.M
	if aa == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	Fn10157(m, b+736, b+448, 3152, 6008280)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	aY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	Fn5014(m, b+768, l1, b+432, b+416, b+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(z+-1) {
		goto o
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+768))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto h
	}
b:
	Fn9120(m, b+672, 2)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bC
	bN = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = d + base.I32_trunc_sat_f64_u(bN)
	av = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695741345908654080
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aw)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if w != 0 {
		goto p
	}
	ax = Fn10115(m, 883736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ax)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	bD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	Fn9394(m, b+672, b+16, 2597856, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = b + 800
c:
	bG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	m.G0 = b + 2864
	return
a:
	return
k:
	g = base.I32_trunc_sat_f64_u(bI)
	goto l
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	Fn9162(m, b+672, b+576, 872064, 6006048)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto n
h:
	n = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if n == 0 {
		goto i
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	s = base.I32_trunc_sat_f64_u(bK)
	if n != 7 {
		goto q
	}
	if s == 0 {
		goto i
	}
q:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = Fn10113(m, af+7914, ae)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ag)
	t = base.I32_wrap_i64(n)
	if t == 81 {
		goto r
	}
	if t != 72 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	if ah == 0 {
		goto t
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn10157(m, b+704, b+224, 97256, 6008352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	Fn9870(m, b+672, b+208, b+192, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	P = *(*float64)(unsafe.Add(a, uint32(b)+672))
	G = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = P
	H = G
	Q = P
u:
	u = 2
	Fn9120(m, b+720, u)
	a = m.M
	bM = *(*float64)(unsafe.Add(a, uint32(b)+720))
	e = d + base.I32_trunc_sat_f64_u(bM)
	as = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695741552067084288
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if v != 0 {
		goto v
	}
	at = Fn10115(m, 883704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(at)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	Fn9394(m, b+672, b+48, 2597784, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = b + 720
	goto c
o:
	if z == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	ad = Fn10003(m, b+384)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto h
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	Fn9106(m, b+672, b+272, b+256, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
i:
	Fn10017(m, 42, 97192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn10157(m, b+688, b+112, 97256, 6321336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	Fn9870(m, b+672, b+96, b+80, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	bL = *(*float64)(unsafe.Add(a, uint32(b)+736))
	H = F
	Q = bL
	goto u
r:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	Fn8778(m, b+640, b+368)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(C+-1) {
		goto w
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+640))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto j
	}
	goto e
t:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	Fn8733(m, b+672, b+160, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	Fn10157(m, b+704, b+336, 97256, 6008424)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	Fn9870(m, b+672, b+320, b+304, b+288)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
w:
	if C == 0 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	al = Fn10003(m, b+352)
	a = m.M
	if al == 0 {
		goto e
	}
	goto j
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	f = b + 720
	goto c
p:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(w)
	f = b + 800
	goto c
}
func Fn5592(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, x, c, e, ap, f, r, aq, y, z, A, ar, as int32
	var B, g, at, h, s, au, C, D, E, av, F, i, aw, j, t, ax int32
	var G, H, I, ay, az, aA, aB, J, k, aC, l, u, aD, K, L, N int32
	var aE, aF, aG, O, n, aH, o, v, aI, P, Q, R, aJ, aK, aL, aM int32
	var S, p, aN, q, w, aO, T, U, V, aP, aQ, aR int32
	var d, aS, aT, aU, aV, W, X, aW, aX, aY, aZ, a0, a1, a2, a3, Y int64
	var Z, a4, a5, a6, a7, aa, ab, ac, ad, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, ae, af, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, ag, ah, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, ai, aj, ak, al, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 float64
	am = m.G0
	b = am - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS == 7 {
		goto j
	}
	e = x
k:
	if e == 0 {
		f = x
		goto l
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ap
l:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[54])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + aq
	z = r & 65535
	A = z << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	bT = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bT
m:
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	Fn9881(m, b+592, b+384, b+368)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	B = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 7 {
		goto n
	}
	g = B
o:
	if g == 0 {
		h = B
		goto p
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = at
p:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + au
	D = s & 65535
	E = D << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	bV = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bV
q:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	F = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto r
	}
	i = F
s:
	if i == 0 {
		j = F
		goto t
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aw
t:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + ax
	H = t & 65535
	I = H << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	bX = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bX
u:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	Fn10157(m, b+496, b+320, 262944, 3324192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	Fn5571(m, b+480, l1, b+304, b+288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	Fn9870(m, b+560, b+272, b+256, b+240)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	J = 0
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg == 7 {
		goto v
	}
	k = J
w:
	if k == 0 {
		l = J
		goto x
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aC
x:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[57])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + aD
	L = u & 65535
	N = L << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bZ = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bZ
y:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	Fn10157(m, b+544, b+208, 3152, 3324336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	Fn9907(m, b+448, b+192)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	O = 0
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bs == 7 {
		goto z
	}
	n = O
A:
	if n == 0 {
		o = O
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aH
B:
	if o == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[58])))
	if int32(uint32(v)>>16) != o {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	P = c + aI
	Q = v & 65535
	R = Q << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	b1 = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = b1
C:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	Fn9876(m, b+448, b+160, b+144, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	aL = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aL == 0 {
		goto D
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	Fn9166(m, b+448, b+96, 111736, b+80, 3324480, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	S = 0
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto E
	}
	p = S
F:
	if p == 0 {
		q = S
		goto G
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aN
G:
	if q == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[59])))
	if int32(uint32(w)>>16) != q {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	T = c + aO
	U = w & 65535
	V = U << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	b3 = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = b3
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	al = 4682073454302724096
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = b + 2656
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(bS)
	goto k
c:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	Fn9162(m, b+448, b+400, 244960, 3323976)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(bU)
	goto o
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	Fn9162(m, b+448, b+352, 269176, 3324048)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bW)
	goto s
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	Fn9162(m, b+448, b+336, 245536, 3324120)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto u
v:
	k = base.I32_trunc_sat_f64_u(bY)
	goto w
f:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	Fn9162(m, b+448, b+224, 245536, 3324264)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto y
z:
	n = base.I32_trunc_sat_f64_u(b0)
	goto A
g:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	Fn9162(m, b+448, b+176, 278256, 3324408)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto C
D:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	p = base.I32_trunc_sat_f64_u(b2)
	goto F
h:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	Fn9162(m, b+448, b+64, 245008, 3324552)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, N, O, d, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var c, k, an, ao, l, e, n, ap, aq, o, ar, as, p, q, at, au int64
	var f, r, av, aw, ax, s, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, g, t, aO, aP, aQ, u, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, h, v, a3, a4, a5, w, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, x, y int64
	var bm, bn int64
	var bo, bp, bq, z, A, br, B, C, i, D, bs, E, F, bt, G, H float64
	var j, I float64
	J = m.G0
	b = J - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+928)) < 131073 {
		goto c
	}
	Fn8678(m, b+928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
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
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k == c {
		goto d
	}
	if k != 7 {
		goto m
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto d
	}
m:
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	Fn10157(m, b+752, b+576, 214592, 3679224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bp
	l = *(*int64)(unsafe.Add(a, uint32(b)+760))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	d = O + l1
	bq = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bq
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	aq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aq
	Fn9870(m, b+736, b+560, b+544, b+528)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(o+-1) {
		goto n
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+736))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	br = *(*float64)(unsafe.Add(a, uint32(d)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = br
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	av = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	Fn9870(m, b+688, b+464, b+448, b+432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(s+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+688))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto g
	}
h:
	bs = *(*float64)(unsafe.Add(a, uint32(d)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bs
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	aO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	Fn9870(m, b+656, b+304, b+288, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(u+-1) {
		goto p
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+656))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto i
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	bt = *(*float64)(unsafe.Add(a, uint32(d)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bt
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	Fn9870(m, b+624, b+176, b+160, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(w+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+624))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto k
	}
l:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto r
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2976
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto s
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	Fn10004(m, l0, b+496, b+480)
	a = m.M
	goto b
n:
	if o == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	Q = Fn10003(m, b+512)
	a = m.M
	if Q == 0 {
		goto f
	}
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
g:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	Fn10157(m, b+864, b+400, 148536, 3679296)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	W = Fn10129(m, b+384, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	i = base.F64_convert_i32_s(W)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = i
	D = float64(0)
	if base.F64_gt(i, D)|base.F64_lt(i, D) != 0 {
		goto t
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	Fn10157(m, b+832, b+368, 148536, 3679368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	Y = Fn10129(m, b+352, 123920, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(Y)
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto u
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn10004(m, l0, b+336, b+320)
	a = m.M
	goto b
o:
	if s == 0 {
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	U = Fn10003(m, b+416)
	a = m.M
	if U == 0 {
		goto h
	}
	goto g
u:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
i:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	Fn10157(m, b+832, b+240, 146680, 3679440)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	ad = Fn10129(m, b+224, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto v
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto b
p:
	if u == 0 {
		goto j
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	ab = Fn10003(m, b+256)
	a = m.M
	if ab == 0 {
		goto j
	}
	goto i
v:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Fn10157(m, b+800, b+112, 148536, 3679512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	ai = Fn10129(m, b+96, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	j = base.F64_convert_i32_s(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	I = float64(0)
	if base.F64_gt(j, I)|base.F64_lt(j, I) != 0 {
		goto w
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn10157(m, b+768, b+80, 148536, 3679584)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	ak = Fn10129(m, b+64, 123920, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(ak)
w:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto x
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
q:
	if w == 0 {
		goto l
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	ag = Fn10003(m, b+128)
	a = m.M
	if ag == 0 {
		goto l
	}
	goto k
x:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, C, h, p, as, d, D, at, au, av int32
	var aw, ax, ay, az, aA, e, g, i, t, u, v, w, x, q, aB, aC int32
	var E, c, aD, aE, F, aF, aG, aH, aI, aJ int32
	var f, aK, aL, G, H, aM, aN, I, aO, aP, aQ, aR, aS, J, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, K, L, N, O, a1, y, P, Q, R, S int64
	var a2, z, T, U, a3, a4, a5, a6, a7, a8, a9, ba, r, bb, V, W int64
	var X, Y, bc, A, Z, aa, ab, ac, bd, B, ad, ae, j, be, bf, bg int64
	var bh, bi, bj, bk, bl, af, ag, bm, bn, bo, s, ah, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx int64
	var by, bz, bA, ai, aj, k, l, bB, n, ak, o, al, bC, bD float64
	am = m.G0
	b = am - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+704)) < 131073 {
		goto g
	}
	Fn8678(m, b+704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	Fn7312(m, b+688, b+376)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 4691284063208603648
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	Fn8774(m, b+592, b+360, b+344)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(by, float64(0)) != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ar + l1
	bz = *(*float64)(unsafe.Add(a, uint32(C)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bz
	I = int64(*(*uint8)(unsafe.Add(a, uint32(C)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	h = b + 560
	p = b + 152
	as = m.G0
	d = as - 48
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if D == 6 {
		goto p
	}
	if D != 33 {
		goto q
	}
	aP = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ
	Fn8721(m, d+32, d+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn8779(m, h, d)
	a = m.M
h:
	m.G0 = d + 48
	J = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(J+-1) {
		goto r
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2752
	return
o:
	e = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = 2
	t = Fn10106(m, e, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+t))) = e
	u = Fn10106(m, e, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+u))) = e
	v = Fn10106(m, e, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+v))) = e
	w = Fn10106(m, e, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+w))) = e
	x = Fn10106(m, e, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+x))) = e
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	q = g + l1
	bB = *(*float64)(unsafe.Add(a, uint32(q)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bB
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(q)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	n = *(*float64)(unsafe.Add(a, uint32(b)+688))
	V = *(*int64)(unsafe.Add(a, uint32(b)+696))
	W = V + -1
	if 3 < uint64(W) {
		goto c
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	X = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(X) {
		goto t
	}
	Y = X
u:
	A = Y
k:
	ak = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	o = *(*float64)(unsafe.Add(a, uint32(l5)))
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto d
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto v
	}
	ab = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ab) {
		goto w
	}
	ac = ab
x:
	B = ac
l:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	ae = 9218868437227405312
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	j = -1618481116086272
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(x) | j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = base.I64_extend_i32_u(w) | j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(v) | j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = base.I64_extend_i32_u(u) | j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(t) | j
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	Fn9895(m, b+592, b+328, b+312, b+296, 11, b+424)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	Fn10157(m, b+592, b+280, 182856, 3761376)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ak
	af = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	al = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = al
	E = 7
	Fn9120(m, b+608, E)
	a = m.M
	bC = *(*float64)(unsafe.Add(a, uint32(b)+608))
	c = g + base.I32_trunc_sat_f64_u(bC)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(af)
	aE = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = 1212696648
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4613937818241073152
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(x)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	if F != 0 {
		goto y
	}
	aF = Fn10115(m, 438944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = base.F64_convert_i32_u(aF)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	Fn9394(m, b+592, b+264, 2258592, b+248)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
z:
	bD = *(*float64)(unsafe.Add(a, uint32(q)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bD
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(q)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	Fn9870(m, b+656, b+232, b+216, b+200)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == 0 {
		goto A
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	Fn10004(m, l0, b+184, b+168)
	a = m.M
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*float64)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(bA))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[61]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(av)>>4) & 1)
	goto h
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto h
i:
	Fn9120(m, b+656, 4)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	Fn10157(m, b+640, b+120, 376, 3759936)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn9306(m, b+592, b+104, b+88)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+688))
	K = *(*int64)(unsafe.Add(a, uint32(b)+696))
	L = K + -1
	if 3 < uint64(L) {
		goto e
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto B
	}
	N = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(N) {
		goto C
	}
	O = N
D:
	y = O
m:
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto f
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto E
	}
	R = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(R) {
		goto F
	}
	S = R
G:
	z = S
n:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	T = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn9895(m, b+624, b+72, b+56, b+40, 2, b+544)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto H
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
r:
	if J == 0 {
		goto j
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aw = Fn10003(m, b+136)
	a = m.M
	if aw == 0 {
		goto j
	}
	goto i
e:
	y = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto m
B:
	if base.F64_ge(k, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
I:
	a1 = Fn9997(m, k)
	a = m.M
	y = a1
	goto m
C:
	O = 9221120237041090560
	goto D
f:
	z = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto n
E:
	if base.F64_ge(l, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
J:
	a2 = Fn9997(m, l)
	a = m.M
	z = a2
	goto n
F:
	S = 9221120237041090560
	goto G
H:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
c:
	A = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto k
s:
	if base.F64_ge(n, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto c
	}
K:
	bc = Fn9997(m, n)
	a = m.M
	A = bc
	goto k
t:
	Y = 9221120237041090560
	goto u
d:
	B = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto l
v:
	if base.F64_ge(o, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto d
	}
L:
	bd = Fn9997(m, o)
	a = m.M
	B = bd
	goto l
w:
	ac = 9221120237041090560
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(F)
	goto z
A:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto b
}
func Fn8199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, R, S, T, U, V, W, n, o, X, p, q, Y int32
	var Z, r, d, aa, ab, ac, ad, ae, af, ag, s, t, ah, ai int32
	var c, u, aj, ak, al, am, an, ao, v, ap, aq, ar, as, at, au, av int64
	var aw, w, f, x, ax, ay, az, y, g, z, A, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, h, B, aP, aQ, aR, C int64
	var i, aS, aT, aU, j, D, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, E, k, be, bf, bg, bh, bi int64
	var F, G, e, H, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var I, J, K, L, N, bu, l, bv, bw, bx, by, bz float64
	O = m.G0
	b = O - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+1056)) < 131073 {
		goto d
	}
	Fn8678(m, b+1056)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(u+-1) {
		goto f
	}
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto e
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aO
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	d = r + l1
	bv = *(*float64)(unsafe.Add(a, uint32(d)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bv
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	Fn9870(m, b+992, b+400, b+384, b+368)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+304)))
	bw = *(*float64)(unsafe.Add(a, uint32(d)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = l
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	aS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	Fn9870(m, b+944, b+352, b+336, b+320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(d)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bx
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = j
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	aV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	Fn9870(m, b+880, b+304, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn8192(m, b+912, l1, b+256, b+240, b+224, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if ae != 7 {
		goto g
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto h
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto i
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	Fn10004(m, l0, b+192, b+176)
	a = m.M
c:
	m.G0 = b + 3104
	return
a:
	return
e:
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	Fn8198(m, b+896, l1, b+672)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	Fn10157(m, b+1040, b+656, 262352, 4535520)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(v+-1) {
		goto j
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto b
	}
k:
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = as
	Fn10157(m, b+1024, b+624, 262352, 4535880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	Fn8196(m, b+896, l1, b+608, b+592)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+896))
	w = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(w) != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto b
	}
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = w
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + l1
	bu = *(*float64)(unsafe.Add(a, uint32(o)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bu
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	ax = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	Fn9870(m, b+960, b+576, b+560, b+544)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+q))) = p
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(q)
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	aE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	aG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	Fn8195(m, b+928, l1, b+528, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto m
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	Fn10004(m, l0, b+432, b+416)
	a = m.M
	goto c
f:
	if u == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	R = Fn10003(m, b+688)
	a = m.M
	if R == 0 {
		goto b
	}
	goto e
j:
	if v == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	U = Fn10003(m, b+640)
	a = m.M
	if U == 0 {
		goto b
	}
	goto k
m:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = l
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	bz = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bz
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = E
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	be = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	Fn9870(m, b+768, b+160, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bi
	s = 0
	t = Fn10106(m, s, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+t))) = s
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(t)
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	bn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn8193(m, b+960, l1, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
i:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto c
n:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto c
}
func Fn8833(m *base.Module, l0 int32) int32 {
	a := m.M
	var cY, cZ, b, c0, aO, f, c1, Q, R, aP, c2, S, T, aQ, aR, U int32
	var aS, aT, aU, aV, aW, c3, V, W, aX, X, aY, aZ, a0, Y, Z, a1 int32
	var a2, aa, a3, ab, ac, B, c4, ad, C, a4, c5, h, c6, c7, a5, ae int32
	var a6, c8, c9, q, da, a7, af, db, a8, r, dc, dd, a9, ba, de, df int32
	var dg, bb, bc, bd, be, dh, di, bf, bg, bh, dj, ag, ah, bi, bj, ai int32
	var bk, bl, aj, ak, bm, dk, al, am, bn, bo, D, bp, dl, E, bq, s int32
	var br, t, bs, dm, an, ao, bt, bu, F, bv, bw, bx, by, ap, c, d int32
	var bz, aq, bA, dn, i, do, dp, bB, dq, ar, as, bC, at, bD, u, au int32
	var bE, bF, av, aw, bG, ax, bH, bI, dr, bJ, bK, ds, j, dt, du, dv int32
	var bL, bM, bN, bO, bP, bQ, ay, v, dw, bR, bS, bT, G, az, bU, bV int32
	var bW, H, bX, bY, bZ, b0, aA, I, J, b1, b2, aB, b3, b4, K, dx int32
	var b5, b6, dy, k, dz, dA, b7, g, b8, aC, b9, dB int32
	var l, L, dC, ca, dD, dE, dF, dG, cb, dH, cc, dI, dJ, cd, ce, cf int64
	var cg, ch, ci, N, dK, dL, cj, dM, dN, dO, dP, dQ, ck, dR, dS, dT int64
	var dU, dV, dW, cl, w, aD, n, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, aE, aF, aG, aH, cx, cy, aI, aJ, O, aK, cz, aL, cA, dX int64
	var dY, dZ, d0, d1, d2, cB int64
	var x, cC, aM, y, cD, cE, cF, z, cG, cH, d3, d4, cI, o, cJ, cK float64
	var cL, cM, cN, cO, e, p, cP, aN, cQ, cR, P, cS, cT, A, cU, cV float64
	var cW, cX float64
	_, _, _, _ = c8, de, df, dh
	cY = 0
	cZ = m.G0
	b = cZ - 320
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int32)(unsafe.Add(a, _consts[62])) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	if l0 == 6 {
		goto n
	}
	x = float64(0)
o:
	c0 = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	f = aO + 80356
	c1 = *(*int32)(unsafe.Add(a, _consts[63]))
	Q = c0
p:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = x
	cC = float64(0)
	if base.F64_gt(x, cC)|base.F64_lt(x, cC) != 0 {
		y = x
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	if l0 == Q {
		goto r
	}
	aM = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aM
	y = aM
q:
	R = 1
t:
	aP = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[62]))
	S = aP
	T = c2
	aQ = aP
u:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	U = int32(int64(aR&127<<(uint(S)%32)) | int64(aQ))
	aS = T + 1
	if aR < 0 {
		S = S + 7
		T = aS
		aQ = U
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = aS
	if U < 1 {
		goto v
	}
	aT = 0
	aU = aT
	aV = aT
w:
	aW = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[62]))
	V = c3
	W = aW
	aX = aW
x:
	X = V + 1
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f+V))))
	aZ = int32(int64(aY&127<<(uint(W)%32)) | int64(aX))
	if aY < 0 {
		V = X
		W = W + 7
		aX = aZ
		goto x
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = X
	Y = X
	Z = a0
	a1 = a0
y:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f+Y))))
	aa = int32(int64(a2&127<<(uint(Z)%32)) | int64(a1))
	a3 = Y + 1
	if a2 < 0 {
		Y = a3
		Z = Z + 7
		a1 = aa
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = a3
	ab = aZ + aV
	ac = aa + ab
	if base.F64_eq(y, float64(0)) != 0 {
		goto c
	}
	if R&1 != 0 {
		goto z
	}
	if aa < 0 {
		goto c
	}
	B = ab
A:
	c4 = 0
	ad = Fn10106(m, c4, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(B)
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	dC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dC
	C = b + 304
	Fn10120(m, C, ad, b+208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	ca = 4679171705678069760
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn10120(m, C, ad, b+192)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dE
	a4 = b + 176
	c5 = m.G0
	h = c5 - 32
	m.G0 = h
	cD = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_ne(cD, float64(0)) != 0 {
		cF = cD
		goto B
	}
	c6 = 0
	c7 = Fn10106(m, c6, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[65])) = 72
	cE = base.F64_convert_i32_u(c7)
	*(*float64)(unsafe.Add(a, _consts[64])) = cE
	cF = cE
B:
	dF = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dG
	Fn10120(m, h+16, base.I32_trunc_sat_f64_u(cF), h)
	a = m.M
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(C))) = cb
	m.G0 = h + 32
	a5 = B + 1
	if a5 < B {
		goto C
	}
	ae = a5
D:
	if ae <= ac {
		B = ae
		goto A
	}
c:
	bf = 1
	bg = aU + bf
	if bg < U {
		aU = bg
		aV = ac + bf
		goto w
	}
v:
	if R&1 != 0 {
		R = 0
		goto t
	}
	bh = 0
	dj = *(*int32)(unsafe.Add(a, _consts[62]))
	ag = bh
	ah = dj
	bi = bh
E:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(f+ah))))
	ai = int32(int64(bj&127<<(uint(ag)%32)) | int64(bi))
	bk = ah + 1
	if bj < 0 {
		ag = ag + 7
		ah = bk
		bi = ai
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = bk
	if ai < 1 {
		goto F
	}
	bl = 0
	aj = bl
	ak = bl
G:
	bm = 0
	dk = *(*int32)(unsafe.Add(a, _consts[62]))
	al = dk
	am = bm
	bn = bm
H:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f+al))))
	D = int32(int64(bo&127<<(uint(am)%32)) | int64(bn))
	bp = al + 1
	if bo < 0 {
		al = bp
		am = am + 7
		bn = D
		goto H
	}
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = bp
	E = Fn10106(m, dl, D)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	if D < 1 {
		aq = aj
		goto I
	}
	bq = 0
	s = aj
	br = bq
	t = bq
J:
	bs = 0
	dm = *(*int32)(unsafe.Add(a, _consts[62]))
	an = dm
	ao = bs
	bt = bs
K:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f+an))))
	F = int32(int64(bu&127<<(uint(ao)%32)) | int64(bt))
	bv = an + 1
	if bu < 0 {
		an = bv
		ao = ao + 7
		bt = F
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = bv
	switch F {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	bw = F + -3
	if bw&1 == 0 {
		goto O
	}
	cI = base.F64_neg(base.F64_convert_i32_s((F + -2) >> 1))
P:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(s)
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	dK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dL
	Fn10147(m, b+304, b+112, b+96)
	a = m.M
	o = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ap = base.I32_trunc_sat_f64_s(o)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(ap)
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	dM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	Fn10120(m, b+304, E, b+80)
	a = m.M
	c = ap
	d = t
d:
	bz = br + 1
	if bz != D {
		s = c
		br = bz
		t = d
		goto J
	}
	if d != 0 {
		goto R
	}
	aq = c
I:
	if base.F64_eq(y, float64(0)) != 0 {
		g = aq
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dO
	bA = b + 304
	dn = m.G0
	i = dn - 32
	m.G0 = i
	cJ = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_ne(cJ, float64(0)) != 0 {
		cL = cJ
		goto S
	}
	do = 0
	dp = Fn10106(m, do, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[65])) = 72
	cK = base.F64_convert_i32_u(dp)
	*(*float64)(unsafe.Add(a, _consts[64])) = cK
	cL = cK
S:
	dP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dQ
	Fn10120(m, i+16, base.I32_trunc_sat_f64_u(cL), i)
	a = m.M
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(bA))) = ck
	m.G0 = i + 32
	g = aq
a:
	b8 = ak + 1
	if b8 < ak {
		goto T
	}
	aC = b8
U:
	if aC < ai {
		aj = g
		ak = aC
		goto G
	}
F:
	b9 = Q + 1
	if b9 != 6 {
		Q = b9
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, _consts[63]))
	m.G0 = b + 320
	return dB - c1
n:
	x = float64(1)
	goto o
r:
	aM = float64(1)
	goto s
z:
	a6 = b + 304
	c8 = 0
	c9 = m.G0
	q = c9 - 16
	m.G0 = q
	da = *(*int32)(unsafe.Add(a, _consts[63]))
	a7 = (da + 1) << 3
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	if a7 <= af {
		goto V
	}
	if af != 0 {
		goto W
	}
	z = float64(4096)
X:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto f
	}
	a8 = base.I32_trunc_sat_f64_s(z)
Y:
	r = a8
Z:
	if r < a7 {
		r = r << 1
		goto Z
	}
	Fn8829(m, q, r)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(q)+8))
	cG = *(*float64)(unsafe.Add(a, uint32(q)))
	cH = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(cH, float64(0)) != 0 {
		goto g
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[63]))
	a9 = dd << 3
	if a9 == dc {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ba+base.I32_trunc_sat_f64_u(cG), ba+base.I32_trunc_sat_f64_u(cH), a9)
g:
	*(*int64)(unsafe.Add(a, _consts[68])) = dH
	de = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = cG
	*(*int32)(unsafe.Add(a, _consts[66])) = r
V:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(a6))) = cc
	m.G0 = q + 16
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[63]))
	d3 = *(*float64)(unsafe.Add(a, _consts[67]))
	bb = dg<<3 + base.I32_trunc_sat_f64_u(d3)
	bc = 2147483647
	if uint32(bb) < uint32(bc) {
		goto aa
	}
	bd = bc
ab:
	be = aO + bd
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = di + 1
	goto c
C:
	ae = 2147483647
	goto D
f:
	db = Fn10005(m, z)
	a = m.M
	a8 = db
	goto Y
W:
	z = base.F64_convert_i32_s(af)
	goto X
aa:
	bd = bb
	goto ab
R:
	bB = 0
	dq = *(*int32)(unsafe.Add(a, _consts[62]))
	ar = bB
	as = dq
	bC = bB
ac:
	at = as + 1
	bD = int32(*(*int8)(unsafe.Add(a, uint32(f+as))))
	u = int32(int64(bD&127<<(uint(ar)%32)) | int64(bC))
	if bD < 0 {
		ar = ar + 7
		as = at
		bC = u
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = at
	if u < 2 {
		goto ad
	}
	if u == 2 {
		g = c
		goto a
	}
	au = 0
	bE = at
ae:
	bF = 0
	av = bF
	aw = bE
	bG = bF
af:
	ax = aw + 1
	bH = int32(*(*int8)(unsafe.Add(a, uint32(f+aw))))
	bI = int32(int64(bH&127<<(uint(av)%32)) | int64(bG))
	if bH < 0 {
		av = av + 7
		aw = ax
		bG = bI
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ax
	if base.F64_eq(y, float64(0)) != 0 {
		bL = ax
		goto ag
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	Fn8836(m, b+272, b+64, bI, d)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto h
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dU
	bJ = b + 304
	bK = b + 48
	ds = m.G0
	j = ds - 32
	m.G0 = j
	cM = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_ne(cM, float64(0)) != 0 {
		cO = cM
		goto ah
	}
	dt = 0
	du = Fn10106(m, dt, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[65])) = 72
	cN = base.F64_convert_i32_u(du)
	*(*float64)(unsafe.Add(a, _consts[64])) = cN
	cO = cN
ah:
	dV = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dW
	Fn10120(m, j+16, base.I32_trunc_sat_f64_u(cO), j)
	a = m.M
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(bJ))) = cl
	m.G0 = j + 32
	dv = *(*int32)(unsafe.Add(a, _consts[62]))
	bL = dv
ag:
	if au != u+-3 {
		au = au + 1
		bE = bL
		goto ae
	}
	g = c
	goto a
N:
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = 4679171705678069760
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	Fn10120(m, b+304, E, b+160)
	a = m.M
	c = s
	d = t
	goto d
M:
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = 4665736360781414400
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	Fn10120(m, b+304, E, b+144)
	a = m.M
	c = s
	d = t
	goto d
L:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dJ
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Fn10120(m, b+304, base.I32_trunc_sat_f64_u(d4), b+128)
	a = m.M
	c = s
	d = t + 1
	goto d
O:
	cI = base.F64_convert_i32_s(bw >> 1)
	goto P
e:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ai
	}
	bx = 2147483647
aj:
	if base.F64_ne(o, o) != 0 {
		goto ak
	}
	by = bx
al:
	ap = by
	goto Q
ai:
	bx = -2147483648
	goto aj
ak:
	by = 0
	goto al
ad:
	bM = 1
	if d < bM {
		ay = bM
		goto am
	}
	bN = d
	bO = 1
an:
	bP = bO * 5
	bQ = bN + -1
	if bQ != 0 {
		bN = bQ
		bO = bP
		goto an
	}
	ay = bP
am:
	if base.F64_eq(y, float64(0)) != 0 {
		g = c
		goto a
	}
	if ay < 1 {
		g = c
		goto a
	}
	v = 0
	e = float64(0)
ao:
	dw = base.I32_rem_u_s(v, int32(5))
	if u != 1 {
		goto ap
	}
	p = base.F64_div(e, float64(5))
	if base.F64_lt(p, float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	cR = base.F64_convert_i32_s(bS)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = cR
	if v == 0 {
		goto as
	}
	cU = base.F64_convert_i32_u(dw)
at:
	if base.F64_eq(cU, cR) != 0 {
		goto au
	}
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	Fn8836(m, b+272, b+32, v, d)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto h
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	b5 = b + 304
	b6 = b + 16
	dy = m.G0
	k = dy - 32
	m.G0 = k
	cV = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_ne(cV, float64(0)) != 0 {
		cX = cV
		goto av
	}
	dz = 0
	dA = Fn10106(m, dz, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[65])) = 72
	cW = base.F64_convert_i32_u(dA)
	*(*float64)(unsafe.Add(a, _consts[64])) = cW
	cX = cW
av:
	d1 = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(k))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = d2
	Fn10120(m, k+16, base.I32_trunc_sat_f64_u(cX), k)
	a = m.M
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(b5))) = cB
	m.G0 = k + 32
au:
	b7 = v + 1
	if ay != b7 {
		v = b7
		e = base.F64_add(e, float64(1))
		goto ao
	}
	g = c
	goto a
h:
	return 0
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bR = 0
		goto aw
	}
	cP = float64(4.294967296e+09)
	aN = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cP)), p)
	if base.F64_lt(aN, float64(0)) != 0 {
		goto ax
	}
	cQ = aN
ay:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cQ))
aw:
	bS = bR
	goto ar
ax:
	cQ = base.F64_add(aN, cP)
	goto ay
as:
	P = float64(5)
	w = base.I64_reinterpret_f64(P)
	aD = w << 1
	if aD == 0 {
		goto i
	}
	if base.F64_ne(P, P) != 0 {
		goto i
	}
	n = base.I64_reinterpret_f64(e)
	bT = 2047
	G = base.I32_wrap_i64(int64(uint64(n)>>52)) & bT
	if G != bT {
		goto az
	}
i:
	cS = base.F64_mul(e, P)
	A = base.F64_div(cS, cS)
b:
	cU = A
	goto at
az:
	cm = n << 1
	if uint64(aD) < uint64(cm) {
		goto aA
	}
	if cm == aD {
		goto aB
	}
	cT = e
aC:
	A = cT
	goto b
aA:
	az = base.I32_wrap_i64(int64(uint64(w)>>52)) & 2047
	if G != 0 {
		goto aD
	}
	bU = 0
	cn = n << 12
	if cn < 0 {
		H = bU
		goto aE
	}
	co = cn
	bV = bU
aF:
	bW = bV + -1
	cp = co << 1
	if -1 < cp {
		co = cp
		bV = bW
		goto aF
	}
	H = bW
aE:
	cq = n << (uint(base.I64_extend_i32_u(1-H)) % 64)
	if az != 0 {
		cs = cq
		bX = H
		goto j
	}
	ct = cq
	bY = H
aG:
	cu = w << 12
	if 0 <= cu {
		goto aH
	}
	aA = 0
aI:
	aE = w << (uint(base.I64_extend_i32_u(1-aA)) % 64)
	aF = ct
	I = bY
	J = aA
aJ:
	if I <= J {
		aI = aF
		aB = I
		goto k
	}
	aG = aF
	b1 = I
aK:
	aH = aG - aE
	if aH <= -1 {
		cx = aG
		goto l
	}
	if aH != 0 {
		cx = aH
		goto l
	}
	A = base.F64_mul(e, float64(0))
	goto b
aB:
	cT = base.F64_mul(e, float64(0))
	goto aC
j:
	aE = w&4503599627370495 | 4503599627370496
	aF = cs
	I = bX
	J = az
	goto aJ
aD:
	cr = n&4503599627370495 | 4503599627370496
	if az == 0 {
		ct = cr
		bY = G
		goto aG
	}
	cs = cr
	bX = G
	goto j
aH:
	cv = cu
	bZ = 0
aL:
	b0 = bZ + -1
	cw = cv << 1
	if -1 < cw {
		cv = cw
		bZ = b0
		goto aL
	}
	aA = b0
	goto aI
k:
	aJ = aI - aE
	if aJ <= -1 {
		O = aI
		goto m
	}
	if aJ != 0 {
		O = aJ
		goto m
	}
	A = base.F64_mul(e, float64(0))
	goto b
aM:
	aI = cy
	aB = J
	goto k
l:
	cy = cx << 1
	b2 = b1 + -1
	if J < b2 {
		aG = cy
		b1 = b2
		goto aK
	}
	goto aM
m:
	if 4503599627370495 < uint64(O) {
		aL = O
		K = aB
		goto aN
	}
	aK = O
	b3 = aB
aO:
	b4 = b3 + -1
	cz = aK << 1
	if uint64(aK) < 2251799813685248 {
		aK = cz
		b3 = b4
		goto aO
	}
	aL = cz
	K = b4
aN:
	if K <= 0 {
		goto aP
	}
	cA = aL + -4503599627370496 | base.I64_extend_i32_u(K)<<52
aQ:
	A = base.F64_reinterpret_i64(cA | n&int64(-9223372036854775807-1))
	goto b
aP:
	cA = int64(uint64(aL) >> (uint(base.I64_extend_i32_u(1-K)) % 64))
	goto aQ
T:
	aC = 2147483647
	goto U
}
func Fn9058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bR, b, bS, i, ag, L, aG, bT, N, O, G, aH, aI, H, ah, aJ int32
	var aK, ai, aL, aM, aN, e, aO, aP, c, aj, ak, bU, al, aQ, am, P int32
	var aR, bV, aS, Q, aT, h, aU, aV, aW, bW, t, I, bX, bY, bZ, an int32
	var b0, aX, ao, R, b1, b2, aY, b3, b4, b5, b6, aZ, a0, ap, S, b7 int32
	var b8, b9, a1, ca, u, J, cb, cc, cd, aq, ce, a2, ar, T, cf, cg int32
	var a3, ch, ci, cj, ck, v, a4, U, a5, a6, a7, as, at, au, a8, av int32
	var cl, cm, a9, ba, V, aw, bb, bc, ax, ay, az, w, W, cn, co, cp int32
	var bd, be, aA, d, bf, cq, cr, cs, ct, cu, bg, bh, x, bi, bj, X int32
	var cv, cw, bk, bl, y, bm, bn, Y, cx, cy, bo, bp, z, bq, br, Z int32
	var cz, cA, bs, bt, A, bu, bv, aa, ab, aB, bw, cB, cC, bx, by, B int32
	var bz, bA, ac, cD, cE, bB, bC, C, bD, bE, ad, D, j, E, bF, bG int32
	var aC, aD, bH, K, bI, bJ, bK, aE, aF, bL, cF, bM int32
	var cG, cH, cI, cJ, cK, cL, cM, f, cN, cO, cP, cQ, bN, cR, cS, cT int64
	var cU, bO, cV, cW, ae, bP, cX int64
	var cY, af, F, g, k, l, bQ, n, o, p, q, r, s float64
	_, _, _, _, _, _, _ = bY, b3, b6, cc, ch, ck, cn
	bR = m.G0
	b = bR - 80
	m.G0 = b
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cG&4294967167 != 67 {
		goto D
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
E:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cM
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = base.I32_trunc_sat_f64_u(cY)
	L = i + ag
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	if aG != -1 {
		e = aG
		goto h
	}
	af = float64(0)
	bT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i+(bT-N)+-4)))
	if O < 0 {
		g = af
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= G {
		goto F
	}
	H = 1
d:
	ah = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if -1 < ah {
		goto G
	}
	if O < N {
		g = af
		goto b
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(O-N), base.F64_convert_i32_u(H)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ai = base.I32_trunc_sat_f64_s(F)
H:
	if ai < 0 {
		g = af
		goto b
	}
	aL = ai
I:
	g = base.F64_convert_i32_u(aL)
b:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_s(g)
h:
	aO = 2147483647
	if uint32(ag) < uint32(aO) {
		goto J
	}
	aP = aO
K:
	c = i + aP
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if f != 67 {
		goto L
	}
	if 1 <= e {
		goto M
	}
	h = 0
e:
	if h != e {
		goto N
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
O:
	m.G0 = b + 80
	return
D:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	Fn9072(m, b+64, b+32)
	a = m.M
	bS = m.ExcPending
	if bS == 0 {
		goto E
	}
	return
F:
	if !(85 <= uint32(G)) {
		H = 2
		goto d
	}
	if !(87 <= uint32(G)) {
		H = 4
		goto d
	}
	if G == 90 {
		goto P
	}
	aH = 8
Q:
	if G == 89 {
		goto R
	}
	aI = aH
S:
	H = aI
	goto d
P:
	aH = 4
	goto Q
R:
	aI = 2
	goto S
i:
	if base.F64_lt(F, float64(0)) != 0 {
		goto T
	}
	aJ = 2147483647
U:
	if base.F64_ne(F, F) != 0 {
		goto V
	}
	aK = aJ
W:
	ai = aK
	goto H
G:
	if ah*H+N <= O {
		aL = ah
		goto I
	}
	g = af
	goto b
T:
	aJ = -2147483648
	goto U
V:
	aK = 0
	goto W
j:
	if base.F64_lt(g, float64(0)) != 0 {
		goto X
	}
	aM = 2147483647
Y:
	if base.F64_ne(g, g) != 0 {
		goto Z
	}
	aN = aM
aa:
	e = aN
	goto h
X:
	aM = -2147483648
	goto Y
Z:
	aN = 0
	goto aa
J:
	aP = ag
	goto K
L:
	aQ = c + 4
	am = 0
	if e == am {
		Q = am
		goto f
	}
	P = aQ
	aR = e
ab:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bV == 37 {
		goto ac
	}
	aS = aR + -1
	if aS == 0 {
		Q = am
		goto f
	}
	P = P + 1
	aR = aS
	goto ab
M:
	aj = c + 4
	ak = 0
ad:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bU == 37 {
		h = ak
		goto e
	}
	al = ak + 1
	if al < e {
		aj = aj + 2
		ak = al
		goto ad
	}
	h = al
	goto e
ae:
	if Q != 0 {
		goto af
	}
	aT = e
ag:
	h = aT
	goto e
f:
	goto ae
ac:
	Q = P
	goto f
af:
	aT = Q - aQ
	goto ag
N:
	aU = e << 1
	aV = aU + 6
	if uint32(aV) < 8193 {
		goto ah
	}
	aW = 67
	bW = m.G0
	t = bW - 32
	m.G0 = t
	I = aV
k:
	bX = *(*int32)(unsafe.Add(a, _consts[69]))
	if bX != 0 {
		goto ai
	}
	Fn10023(m)
	a = m.M
	goto k
g:
	a4 = 2147483647
	if uint32(v) < uint32(a4) {
		goto aj
	}
	U = a4
ak:
	if 1 <= h {
		goto al
	}
	a5 = 0
	ax = a5
	ay = a5
am:
	if e <= h {
		bH = ax
		K = ay
		goto an
	}
	az = ax
	w = h
	W = ay
ao:
	cn = base.B2i32(f != 67)
	if f != 67 {
		goto ap
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+w<<1)+4)))
	l = base.F64_convert_i32_u(co)
aq:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aA = base.I32_trunc_sat_f64_s(l)
ar:
	d = w + 1
	if aA != 37 {
		D = aA
		goto a
	}
	bf = w + 6
	if e < bf {
		goto m
	}
	if f != 67 {
		goto as
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+4)))
	bQ = base.F64_convert_i32_u(cq)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = bQ
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	bP = 4637933560005656576
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	cX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	cs = Fn10151(m, b+16, b)
	a = m.M
	switch cs {
	case 0, 2:
		goto m
	default:
	}
	if f != 67 {
		goto au
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1+6))))
	n = base.F64_convert_i32_u(ct)
av:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto n
	}
	x = base.I32_trunc_sat_f64_s(n)
aw:
	bi = x + -48
	if uint32(bi) < 10 {
		X = bi
		goto o
	}
	if 5 < uint32(x+-65) {
		goto ax
	}
	X = x + -55
o:
	if f != 67 {
		goto ay
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1+8))))
	o = base.F64_convert_i32_u(cv)
az:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(o)
aA:
	bm = y + -48
	if uint32(bm) < 10 {
		Y = bm
		goto q
	}
	if 5 < uint32(y+-65) {
		goto aB
	}
	Y = y + -55
q:
	if f != 67 {
		goto aC
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1+10))))
	p = base.F64_convert_i32_u(cx)
aD:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto r
	}
	z = base.I32_trunc_sat_f64_s(p)
aE:
	bq = z + -48
	if uint32(bq) < 10 {
		Z = bq
		goto s
	}
	if 5 < uint32(z+-65) {
		goto aF
	}
	Z = z + -55
s:
	if f != 67 {
		goto aG
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1+12))))
	q = base.F64_convert_i32_u(cz)
aH:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto t
	}
	A = base.I32_trunc_sat_f64_s(q)
aI:
	bu = A + -48
	if uint32(bu) < 10 {
		aa = bu
		goto u
	}
	if 5 < uint32(A+-65) {
		goto aJ
	}
	aa = A + -55
u:
	ab = 37
	if X < 0 {
		D = ab
		goto a
	}
	if Y < 0 {
		D = ab
		goto a
	}
	if Z < 0 {
		D = ab
		goto a
	}
	if aa < 0 {
		j = ab
		E = d
		goto c
	}
	j = Y<<8 | X<<12 | Z<<4 | aa
	E = bf
c:
	bF = 1
	*(*uint16)(unsafe.Add(a, uint32(i+U+W<<(uint(bF)%32))+4)) = uint16(j)
	bG = W + bF
	if bG < W {
		goto aK
	}
	aC = bG
aL:
	if az < j {
		goto aM
	}
	aD = az
aN:
	if E < e {
		az = aD
		w = E
		W = aC
		goto ao
	}
	bH = aD
	K = aC
an:
	bI = 0
	if bI < K {
		goto aO
	}
	bJ = bI
aP:
	*(*int32)(unsafe.Add(a, uint32(i+v))) = bJ
	if 255 < bH {
		goto aQ
	}
	if K < 1 {
		goto aR
	}
	bK = U + i + 4
	aE = bK
	aF = bK
	bL = K
aS:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cF)
	bM = bL + -1
	if bM != 0 {
		aE = aE + 2
		aF = aF + 1
		bL = bM
		goto aS
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
aT:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(v)
	goto O
ah:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU+13)>>3))+uint32(_consts[70]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[71]))))
	ap = aZ * 12
	S = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[72])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[73])))
	if uint32(b7) <= uint32(S) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[72]))) = S + a0
	b8 = *(*int32)(unsafe.Add(a, _consts[74]))
	b9 = 67
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(S)>>4)))) = uint8(b9)
	v = S
	goto g
aV:
	v = aY
	goto g
aW:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = b4
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	cS = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(cS) >> 20)
	b5 = *(*int32)(unsafe.Add(a, _consts[77]))
	b6 = Fn9991(m, b5, 33555012, t)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = t + 32
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[72]))) = R + aX
	b2 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(R)>>4)))) = uint8(aW)
	aY = R
	goto v
ai:
	bY = 0
	cP = *(*int64)(unsafe.Add(a, _consts[78]))
	cQ = *(*int64)(unsafe.Add(a, _consts[79]))
	bN = cP + cQ
	cR = Fn10050(m)
	a = m.M
	if bN < cR {
		goto aY
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, bN)
	a = m.M
aY:
	if !(uint32(I) < 8193) {
		bZ = Fn10052(m, I, aW)
		a = m.M
		aY = bZ
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[70]))))
	b0 = Fn10048(m, an)
	a = m.M
	if b0 == 0 {
		goto aW
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[71]))))
	ao = an * 12
	R = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[72])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[73])))
	if uint32(b1) <= uint32(R) {
		I = aX
		goto k
	}
	goto aX
aU:
	a1 = 67
	ca = m.G0
	u = ca - 32
	m.G0 = u
	J = a0
w:
	cb = *(*int32)(unsafe.Add(a, _consts[69]))
	if cb != 0 {
		goto aZ
	}
	Fn10023(m)
	a = m.M
	goto w
a0:
	v = a3
	goto g
a1:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = ci
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	cW = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(cW) >> 20)
	cj = *(*int32)(unsafe.Add(a, _consts[77]))
	ck = Fn9991(m, cj, 33555012, u)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = u + 32
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[72]))) = T + a2
	cg = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(T)>>4)))) = uint8(a1)
	a3 = T
	goto x
aZ:
	cc = 0
	cT = *(*int64)(unsafe.Add(a, _consts[78]))
	cU = *(*int64)(unsafe.Add(a, _consts[79]))
	bO = cT + cU
	cV = Fn10050(m)
	a = m.M
	if bO < cV {
		goto a3
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, bO)
	a = m.M
a3:
	if !(uint32(J) < 8193) {
		cd = Fn10052(m, J, a1)
		a = m.M
		a3 = cd
		goto x
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[70]))))
	ce = Fn10048(m, aq)
	a = m.M
	if ce == 0 {
		goto a1
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[71]))))
	ar = aq * 12
	T = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[72])))
	cf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[73])))
	if uint32(cf) <= uint32(T) {
		J = a2
		goto w
	}
	goto a2
aj:
	U = v
	goto ak
al:
	a6 = 4
	a7 = c + a6
	as = 0
	at = U + i + a6
	au = a7
	a8 = h
	av = a7
a4:
	if f != 67 {
		goto a5
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	k = base.F64_convert_i32_u(cl)
a6:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto y
	}
	V = base.I32_trunc_sat_f64_s(k)
a7:
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(V)
	if as < V {
		goto a8
	}
	aw = as
a9:
	bb = 2
	bc = a8 + -1
	if bc != 0 {
		as = aw
		at = at + bb
		au = au + bb
		a8 = bc
		av = av + 1
		goto a4
	}
	ax = aw
	ay = h
	goto am
a5:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	k = base.F64_convert_i32_u(cm)
	goto a6
y:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ba
	}
	a9 = 2147483647
bb:
	if base.F64_ne(k, k) != 0 {
		goto bc
	}
	ba = a9
bd:
	V = ba
	goto a7
ba:
	a9 = -2147483648
	goto bb
bc:
	ba = 0
	goto bd
a8:
	aw = V
	goto a9
ap:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c+w)+4)))
	l = base.F64_convert_i32_u(cp)
	goto aq
l:
	if base.F64_lt(l, float64(0)) != 0 {
		goto be
	}
	bd = 2147483647
bf:
	if base.F64_ne(l, l) != 0 {
		goto bg
	}
	be = bd
bh:
	aA = be
	goto ar
be:
	bd = -2147483648
	goto bf
bg:
	be = 0
	goto bh
a:
	j = D
	E = d
	goto c
m:
	aB = 37
	bw = w + 3
	if e < bw {
		D = aB
		goto a
	}
	if f != 67 {
		goto bi
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+4)))
	r = base.F64_convert_i32_u(cB)
bj:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto z
	}
	B = base.I32_trunc_sat_f64_s(r)
bk:
	bz = B + -48
	if uint32(bz) < 10 {
		ac = bz
		goto A
	}
	if 5 < uint32(B+-65) {
		goto bl
	}
	ac = B + -55
A:
	if f != 67 {
		goto bm
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1+6))))
	s = base.F64_convert_i32_u(cD)
bn:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto B
	}
	C = base.I32_trunc_sat_f64_s(s)
bo:
	bD = C + -48
	if uint32(bD) < 10 {
		ad = bD
		goto C
	}
	if 5 < uint32(C+-65) {
		goto bp
	}
	ad = C + -55
C:
	if ac < 0 {
		D = aB
		goto a
	}
	if ad < 0 {
		j = aB
		E = d
		goto c
	}
	j = ad | ac<<4
	E = bw
	goto c
as:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+4)))
	bQ = base.F64_convert_i32_u(cr)
	goto at
au:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+5)))
	n = base.F64_convert_i32_u(cu)
	goto av
n:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bq
	}
	bg = 2147483647
br:
	if base.F64_ne(n, n) != 0 {
		goto bs
	}
	bh = bg
bt:
	x = bh
	goto aw
bq:
	bg = -2147483648
	goto br
bs:
	bh = 0
	goto bt
ax:
	if uint32(x+-97) < 6 {
		goto bu
	}
	bj = -1
bv:
	X = bj
	goto o
bu:
	bj = x + -87
	goto bv
ay:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+6)))
	o = base.F64_convert_i32_u(cw)
	goto az
p:
	if base.F64_lt(o, float64(0)) != 0 {
		goto bw
	}
	bk = 2147483647
bx:
	if base.F64_ne(o, o) != 0 {
		goto by
	}
	bl = bk
bz:
	y = bl
	goto aA
bw:
	bk = -2147483648
	goto bx
by:
	bl = 0
	goto bz
aB:
	if uint32(y+-97) < 6 {
		goto bA
	}
	bn = -1
bB:
	Y = bn
	goto q
bA:
	bn = y + -87
	goto bB
aC:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+7)))
	p = base.F64_convert_i32_u(cy)
	goto aD
r:
	if base.F64_lt(p, float64(0)) != 0 {
		goto bC
	}
	bo = 2147483647
bD:
	if base.F64_ne(p, p) != 0 {
		goto bE
	}
	bp = bo
bF:
	z = bp
	goto aE
bC:
	bo = -2147483648
	goto bD
bE:
	bp = 0
	goto bF
aF:
	if uint32(z+-97) < 6 {
		goto bG
	}
	br = -1
bH:
	Z = br
	goto s
bG:
	br = z + -87
	goto bH
aG:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+8)))
	q = base.F64_convert_i32_u(cA)
	goto aH
t:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bI
	}
	bs = 2147483647
bJ:
	if base.F64_ne(q, q) != 0 {
		goto bK
	}
	bt = bs
bL:
	A = bt
	goto aI
bI:
	bs = -2147483648
	goto bJ
bK:
	bt = 0
	goto bL
aJ:
	if uint32(A+-97) < 6 {
		goto bM
	}
	bv = -1
bN:
	aa = bv
	goto u
bM:
	bv = A + -87
	goto bN
bi:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+4)))
	r = base.F64_convert_i32_u(cC)
	goto bj
z:
	if base.F64_lt(r, float64(0)) != 0 {
		goto bO
	}
	bx = 2147483647
bP:
	if base.F64_ne(r, r) != 0 {
		goto bQ
	}
	by = bx
bR:
	B = by
	goto bk
bO:
	bx = -2147483648
	goto bP
bQ:
	by = 0
	goto bR
bl:
	if uint32(B+-97) < 6 {
		goto bS
	}
	bA = -1
bT:
	ac = bA
	goto A
bS:
	bA = B + -87
	goto bT
bm:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+5)))
	s = base.F64_convert_i32_u(cE)
	goto bn
B:
	if base.F64_lt(s, float64(0)) != 0 {
		goto bU
	}
	bB = 2147483647
bV:
	if base.F64_ne(s, s) != 0 {
		goto bW
	}
	bC = bB
bX:
	C = bC
	goto bo
bU:
	bB = -2147483648
	goto bV
bW:
	bC = 0
	goto bX
bp:
	if uint32(C+-97) < 6 {
		goto bY
	}
	bE = -1
bZ:
	ad = bE
	goto C
bY:
	bE = C + -87
	goto bZ
aK:
	aC = 2147483647
	goto aL
aM:
	aD = j
	goto aN
aO:
	bJ = K
	goto aP
aQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	goto aT
}
func Fn9660(m *base.Module, l0 int32) {
	b := m.M
	var T, a, U, V, W, t, u, f, X, Y, Z, aa, ab, ac, ad, v int32
	var w, g, x, n, ae, af, ag, y, ah, ai, aj, ak, al, z, A, h int32
	var B, o, am, an, ao, C, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB int32
	var c, aC, aD, aE, aF, aG, aH, D, E, aI, aJ, aK, aL, aM, aN, i int64
	var aO, p, F, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, k, a3, a4, G, a5, j, a6, q, H, a7, a8, r, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, l int64
	var I, br, bs, J, bt, bu, bv, bw, K, L, bx, by, bz, bA, bB, bC int64
	var bD, bE int64
	var d, bF, N, O, bG, bH, P, bI, e, bJ, bK, Q, bL, s, bM, R float64
	var S float64
	T = m.G0
	a = T - 2768
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto i
	}
	U = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(U-(a+688)) < 131073 {
		goto i
	}
	Fn8678(m, a+688)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	aC = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aC
	aD = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	Fn9881(m, a+672, a+496, a+480)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	u = Fn10106(m, t, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(u)
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(u+f))) = t
	d = float64(0)
q:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aF
	Fn10157(m, a+656, a+464, 1140656, 6346176)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(a)+664))
	if Y != 72 {
		goto r
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+656))
	Z = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(bF))))
	O = base.F64_convert_i32_u(Z)
s:
	if base.F64_lt(d, O) != 0 {
		goto j
	}
t:
	m.G0 = a + 2768
	return
a:
	return
j:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aN
	Fn10157(m, a+624, a+400, 1140656, 6346248)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = d
	v = *(*int32)(unsafe.Add(b, uint32(a)+632))
	if v != 72 {
		goto u
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(d)
v:
	if 2147483646 < uint32(g) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto l
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+624))
	x = base.I32_trunc_sat_f64_u(bG)
	n = f + x
	ae = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(ae) <= uint32(g) {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(af) <= uint32(g) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(b, uint32(n)+4))
	i = *(*int64)(unsafe.Add(b, uint32(f+ag+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto w
	}
	e = base.F64_reinterpret_i64(i)
	k = 1
m:
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = e
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a4
	Fn10157(m, a+2752, a+272, 1110304, 6346320)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = G
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a5
	z = base.I32_wrap_i64(G)
	if z != 72 {
		goto x
	}
	if k != 1 {
		goto f
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(e)
y:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+624))
	B = base.I32_trunc_sat_f64_u(bJ)
	o = f + B
	am = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(am) <= uint32(h) {
		goto d
	}
	an = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(an) <= uint32(h) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(o)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+ao+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto z
	}
	r = 1
	s = base.F64_reinterpret_i64(j)
p:
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = s
g:
	at = *(*int32)(unsafe.Add(b, uint32(a)+616))
	if at != 0 {
		goto b
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.I32_trunc_sat_f64_u(bM) != 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bq
	au = Fn10129(m, a+144, 1155768, 3)
	b = m.M
	if au != 0 {
		goto b
	}
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = l
	I = 4619567317775286272
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = l
	br = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bs
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	Fn9874(m, a+544, a+128, a+112, a+96)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bu
	aw = Fn10129(m, a+80, 1155776, 7)
	b = m.M
	if aw == 0 {
		goto h
	}
	if base.I32_wrap_i64(k) != 72 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(e))))
	S = base.F64_convert_i32_u(ax)
B:
	if base.F64_gt(S, float64(8)) != 0 {
		goto b
	}
h:
	d = base.F64_add(d, float64(1))
	goto q
C:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aL
	ab = Fn10149(m, a+432, a+416)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto t
	}
	goto j
r:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aH
	Fn9872(m, a+2752, a+448)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	D = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = D
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = N
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = E
	if D != E {
		goto C
	}
	O = N
	goto s
e:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	e = bI
	k = a2
	goto m
u:
	if v&-129 != 67 {
		goto D
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aX
	Fn9060(m, a+2752, a+352, a+336)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto E
	}
	w = 0
F:
	g = w
	goto v
E:
	w = -1
	goto F
l:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aT
	Fn9878(m, a+2752, a+320, a+304)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(x)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = F
	aP = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aP
	Fn9424(m, a+2752, a+288, g)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
w:
	if i&4398046511104 == 0 {
		goto G
	}
	y = a + 2752
	*(*int64)(unsafe.Add(b, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	P = bH
	p = aO
H:
	if base.I32_wrap_i64(p) != 0 {
		e = P
		k = p
		goto m
	}
	goto c
G:
	P = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	p = int64(uint64(i)>>43) & 255
	goto H
D:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a1
	Fn9878(m, a+2752, a+384, a+368)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
f:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bm
	Fn9878(m, a+2752, a+224, a+208)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bo
	goto g
x:
	if z&-129 != 67 {
		goto f
	}
	if k != 1 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bg
	Fn9060(m, a+2752, a+256, a+240)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bi
	goto g
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto I
	}
	A = 0
J:
	h = A
	goto y
I:
	A = -1
	goto J
o:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bc
	Fn9878(m, a+608, a+192, a+176)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
d:
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(B)
	H = 72
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a7
	Fn9424(m, a+2752, a+160, h)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	bL = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	r = a8
	s = bL
	goto p
z:
	if j&4398046511104 == 0 {
		goto K
	}
	C = a + 2752
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	q = a6
	Q = bK
L:
	if base.I32_wrap_i64(q) != 0 {
		r = q
		s = Q
		goto p
	}
	goto d
K:
	q = int64(uint64(j)>>43) & 255
	Q = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto L
b:
	bB = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a))) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bE
	Fn9643(m, a+2752, a+16, a)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
M:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bA
	az = Fn10149(m, a+48, a+32)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 1 {
		goto h
	}
	goto b
A:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bw
	Fn9872(m, a+2752, a+64)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	K = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = K
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4620693217682128896
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = L
	if K != L {
		goto M
	}
	S = R
	goto B
}
func Fn9723(m *base.Module, l0 int32) {
	b := m.M
	var U, a, V, W, X, e, Y, Z, aa, ab, B, ac, ad, ae, af, C int32
	var D, t, u, E, v, g, h, ag, ah, ai, aj, ak, al, am, an, F int32
	var w, i, x, ao, y, f, ap, aq, ar, as int32
	var c, G, H, at, au, av, aw, ax, ay, d, az, aA, j, aB, I, aC int64
	var aD, J, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, K, aO, aP, aQ int64
	var aR, k, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, z, A, l, n, L, N, be, bf int64
	var O, P, o, p, q, bg, bh, bi, bj, bk, bl, Q, R, r, s, S int64
	var T, bm, bn int64
	var bo, bp, bq float64
	U = m.G0
	a = U - 3120
	m.G0 = a
	if 33030144 <= uint32(a+1072) {
		goto c
	}
	V = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(V-(a+1072)) < 131073 {
		goto c
	}
	Fn8678(m, a+1072)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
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
	X = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	bo = *(*float64)(unsafe.Add(b, _consts[82]))
	Y = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(bo))+12))
	if Y == X {
		goto e
	}
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = G
	H = 4697807122098814976
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = G
	at = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = at
	au = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = au
	Fn9303(m, a+1040, a+672, a+656, -272098663)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aw
	ax = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ax
	ay = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ay
	Fn9881(m, a+1056, a+640, a+624)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	j = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aB
	if j == 0 {
		goto d
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	B = base.I32_trunc_sat_f64_u(bp)
	if j != 7 {
		goto g
	}
	if B == 0 {
		goto d
	}
g:
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = I
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aD
	J = 4697533756020359168
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = I
	Fn9674(m, a+1040, a+560, a+544)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = 4607182418800017408
	if base.I32_wrap_i64(j) != 72 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(b, uint32(e+B)+12))
	if ad == 0 {
		goto i
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aF
	Fn10157(m, a+976, a+448, 1110912, 6346536)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aN
	Fn9876(m, a+992, a+432, a+416, a+400, a+384)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a1
k:
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aj != 72 {
		goto l
	}
	bq = *(*float64)(unsafe.Add(b, uint32(l0)))
	ak = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(bq))+12))
	if ak == 0 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bd
	Fn10157(m, a+848, a+160, 1110912, 6346608)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = z
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = l
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = L
	N = 4697533756020359168
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	be = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	Fn9933(m, a+848, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = a + 3120
	return
a:
	return
e:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d
	az = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = az
	aA = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aA
	Fn8738(m, a+1056, a+608, a+592, a+576)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 1110960)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a3
	Fn10157(m, a+960, a+528, 1110912, 6351512)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bb
	Fn9876(m, a+1008, a+512, a+496, a+480, a+464)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto k
i:
	C = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	D = 72
	t = Fn10049(m, C, D)
	b = m.M
	u = e + t
	K = 2
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = K
	E = 16
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = t + E
	v = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = v
	g = Fn10049(m, C, D)
	b = m.M
	h = e + g
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = g + E
	*(*int32)(unsafe.Add(b, uint32(h))) = v
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aP
	Fn10109(m, g, v, a+368)
	b = m.M
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aR
	Fn10109(m, g, 1, a+352)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(h))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(t)
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aZ
	Fn8740(m, a+992, a+336, a+320, a+304, a+288, a+272)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
l:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bl
	Fn10157(m, a+848, a+256, 1110912, 6351584)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = R
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = s
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = S
	T = 4697533756020359168
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = Q
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = T
	Fn9933(m, a+848, a+240, a+224, a+208, a+192, a+176)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	an = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	F = 72
	w = Fn10049(m, an, F)
	b = m.M
	i = e + w
	O = -536561673241072
	*(*int64)(unsafe.Add(b, uint32(i)+16)) = O
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	x = 16
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = w + x
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	ao = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	y = Fn10049(m, ao, F)
	b = m.M
	f = e + y
	*(*int64)(unsafe.Add(b, uint32(f)+32)) = O
	P = -2243003720663040
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = P
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = P
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 3
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = y + x
	*(*int32)(unsafe.Add(b, uint32(f))) = 3
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = o
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(w)
	q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	bi = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	bj = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a))) = bj
	Fn8740(m, a+848, a+64, a+48, a+32, a+x, a)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10167(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, e, k, l int32
	var n, o, p, q, r, s int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[85])) = g
	n = *(*int64)(unsafe.Add(a, _consts[86]))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[86])) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = n
	p = *(*int64)(unsafe.Add(a, _consts[87]))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[87])) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, _consts[88])) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[69]))
	if c == i {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[90]))
	d = int32(uint32(b) >> 5)
	e = j + d&134217472 + d&224
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if r&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(s^-1) == 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)))) = uint8(l)
a:
	return
}
func Fn17955(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bx, c, aq, d, A, B, C, D, ar, as, at, E, F, G, H, au int32
	var I, av, b int32
	var e int64
	var f, aw, ax, ay, J, K, az, aA, aB, aC, aD, aE, aF, aG, aH, g float64
	var aI, aJ, aK, L, h, aL, aM, aN, N, aO, aP, aQ, aR, aS, aT, O float64
	var aU, aV, aW, aX, aY, aZ, P, a0, a1, a2, a3, a4, a5, by, a6, bz float64
	var bA, i, a7, a8, a9, Q, R, j, k, w, S, ba, s, bb, T, bc float64
	var U, bd, be, V, W, X, l, n, x, Y, bf, t, bg, Z, bh, aa float64
	var bi, bj, ab, ac, ad, o, p, y, ae, bk, u, bl, af, bm, ag, bn float64
	var bo, ah, ai, aj, bp, bq, br, q, r, z, ak, bs, v, bt, al, bu float64
	var am, bv, bw, an, ao, ap float64
	bx = m.G0
	c = bx - 48
	m.G0 = c
	e = base.I64_reinterpret_f64(l0)
	aq = base.I32_wrap_i64(int64(uint64(e) >> 32))
	d = aq & 2147483647
	if 1074752122 < uint32(d) {
		if uint32(d) < 1075594812 {
			if uint32(d) < 1075183037 {
				if d == 1074977148 {
					i = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					E = base.I32_trunc_sat_f64_s(i)
					a7 = base.F64_add(l0, base.F64_mul(i, float64(-1.5707963267341256)))
					a8 = base.F64_mul(i, float64(6.077100506506192e-11))
					a9 = base.F64_sub(a7, a8)
					if base.F64_lt(a9, float64(-0.7853981633974483)) != 0 {
						R = base.F64_add(i, float64(-1))
						F = E + -1
						j = R
						k = base.F64_add(l0, base.F64_mul(R, float64(-1.5707963267341256)))
						w = base.F64_mul(R, float64(6.077100506506192e-11))
					} else {
						if base.F64_gt(a9, float64(0.7853981633974483)) == 0 {
							F = E
							j = i
							k = a7
							w = a8
						} else {
							Q = base.F64_add(i, float64(1))
							F = E + 1
							j = Q
							k = base.F64_add(l0, base.F64_mul(Q, float64(-1.5707963267341256)))
							w = base.F64_mul(Q, float64(6.077100506506192e-11))
						}
					}
					S = base.F64_sub(k, w)
					*(*float64)(unsafe.Add(a, uint32(l1))) = S
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(S)&9218868437227405312) {
						V = S
						W = k
						X = w
					} else {
						ba = base.F64_mul(j, float64(6.077100506303966e-11))
						s = base.F64_sub(k, ba)
						bb = base.F64_sub(base.F64_mul(j, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(k, s), ba))
						T = base.F64_sub(s, bb)
						*(*float64)(unsafe.Add(a, uint32(l1))) = T
						if uint64(base.I64_reinterpret_f64(T)&9151314442816847872) <= 4395513236313604095 {
							bc = base.F64_mul(j, float64(2.0222662487111665e-21))
							U = base.F64_sub(s, bc)
							bd = base.F64_sub(base.F64_mul(j, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(s, U), bc))
							be = base.F64_sub(U, bd)
							*(*float64)(unsafe.Add(a, uint32(l1))) = be
							V = be
							W = U
							X = bd
						} else {
							V = T
							W = s
							X = bb
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(W, V), X)
					b = F
				} else {
					if e < 0 {
						aR = base.F64_add(l0, float64(4.712388980202377))
						aS = float64(1.8231301519518578e-10)
						aT = base.F64_add(aR, aS)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aT
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aR, aT), aS)
						b = -3
					} else {
						aO = base.F64_add(l0, float64(-4.712388980202377))
						aP = float64(-1.8231301519518578e-10)
						aQ = base.F64_add(aO, aP)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aQ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aO, aQ), aP)
						b = 3
					}
				}
			} else {
				if d != 1075388923 {
					if e < 0 {
						aX = base.F64_add(l0, float64(6.2831853069365025))
						aY = float64(2.430840202602477e-10)
						aZ = base.F64_add(aX, aY)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aZ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aX, aZ), aY)
						b = -4
					} else {
						aU = base.F64_add(l0, float64(-6.2831853069365025))
						aV = float64(-2.430840202602477e-10)
						aW = base.F64_add(aU, aV)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aW
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aU, aW), aV)
						b = 4
					}
				} else {
					h = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					C = base.I32_trunc_sat_f64_s(h)
					aL = base.F64_add(l0, base.F64_mul(h, float64(-1.5707963267341256)))
					aM = base.F64_mul(h, float64(6.077100506506192e-11))
					aN = base.F64_sub(aL, aM)
					if base.F64_lt(aN, float64(-0.7853981633974483)) == 0 {
						if base.F64_gt(aN, float64(0.7853981633974483)) == 0 {
							G = C
							l = h
							n = aL
							x = aM
						} else {
							O = base.F64_add(h, float64(1))
							G = C + 1
							l = O
							n = base.F64_add(l0, base.F64_mul(O, float64(-1.5707963267341256)))
							x = base.F64_mul(O, float64(6.077100506506192e-11))
						}
					} else {
						N = base.F64_add(h, float64(-1))
						G = C + -1
						l = N
						n = base.F64_add(l0, base.F64_mul(N, float64(-1.5707963267341256)))
						x = base.F64_mul(N, float64(6.077100506506192e-11))
					}
					Y = base.F64_sub(n, x)
					*(*float64)(unsafe.Add(a, uint32(l1))) = Y
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(Y)&9218868437227405312) {
						ab = Y
						ac = n
						ad = x
					} else {
						bf = base.F64_mul(l, float64(6.077100506303966e-11))
						t = base.F64_sub(n, bf)
						bg = base.F64_sub(base.F64_mul(l, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(n, t), bf))
						Z = base.F64_sub(t, bg)
						*(*float64)(unsafe.Add(a, uint32(l1))) = Z
						if uint64(base.I64_reinterpret_f64(Z)&9151314442816847872) <= 4395513236313604095 {
							bh = base.F64_mul(l, float64(2.0222662487111665e-21))
							aa = base.F64_sub(t, bh)
							bi = base.F64_sub(base.F64_mul(l, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(t, aa), bh))
							bj = base.F64_sub(aa, bi)
							*(*float64)(unsafe.Add(a, uint32(l1))) = bj
							ab = bj
							ac = aa
							ad = bi
						} else {
							ab = Z
							ac = t
							ad = bg
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ac, ab), ad)
					b = G
				}
			}
		} else {
			if 1094263291 <= uint32(d) {
				if uint32(d) < 2146435072 {
					a1 = base.F64_reinterpret_i64(e&4503599627370495 | 4710765210229538816)
					a2 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a1))
					*(*float64)(unsafe.Add(a, uint32(c)+8)) = a2
					a3 = float64(1.6777216e+07)
					a4 = base.F64_mul(base.F64_sub(a1, a2), a3)
					a5 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a4))
					*(*float64)(unsafe.Add(a, uint32(c)+16)) = a5
					*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(base.F64_sub(a4, a5), a3)
					D = c + 24
					ar = 4
					for {
						as = ar + -1
						by = *(*float64)(unsafe.Add(a, uint32(D)))
						if base.F64_eq(by, float64(0)) != 0 {
							D = D + -8
							ar = as
							continue
						}
						break
						break
					}
					at = Fn17952(m, c+8, c+32, int32(uint32(d)>>20)+-1046, as, 1)
					a = m.M
					a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
					if -1 < e {
						*(*float64)(unsafe.Add(a, uint32(l1))) = a6
						bA = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = bA
						b = at
					} else {
						*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(a6)
						bz = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(bz)
						b = 0 - at
					}
				} else {
					a0 = base.F64_sub(l0, l0)
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = a0
					*(*float64)(unsafe.Add(a, uint32(l1))) = a0
					b = 0
				}
			} else {
				g = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
				B = base.I32_trunc_sat_f64_s(g)
				aI = base.F64_add(l0, base.F64_mul(g, float64(-1.5707963267341256)))
				aJ = base.F64_mul(g, float64(6.077100506506192e-11))
				aK = base.F64_sub(aI, aJ)
				if base.F64_lt(aK, float64(-0.7853981633974483)) == 0 {
					if base.F64_gt(aK, float64(0.7853981633974483)) == 0 {
						H = B
						o = g
						p = aI
						y = aJ
					} else {
						P = base.F64_add(g, float64(1))
						H = B + 1
						o = P
						p = base.F64_add(l0, base.F64_mul(P, float64(-1.5707963267341256)))
						y = base.F64_mul(P, float64(6.077100506506192e-11))
					}
				} else {
					L = base.F64_add(g, float64(-1))
					H = B + -1
					o = L
					p = base.F64_add(l0, base.F64_mul(L, float64(-1.5707963267341256)))
					y = base.F64_mul(L, float64(6.077100506506192e-11))
				}
				ae = base.F64_sub(p, y)
				*(*float64)(unsafe.Add(a, uint32(l1))) = ae
				au = int32(uint32(d) >> 20)
				if au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ae))>>52))&2047 <= 16 {
					ah = ae
					ai = p
					aj = y
				} else {
					bk = base.F64_mul(o, float64(6.077100506303966e-11))
					u = base.F64_sub(p, bk)
					bl = base.F64_sub(base.F64_mul(o, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(p, u), bk))
					af = base.F64_sub(u, bl)
					*(*float64)(unsafe.Add(a, uint32(l1))) = af
					if 50 <= au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(af))>>52))&2047 {
						bm = base.F64_mul(o, float64(2.0222662487111665e-21))
						ag = base.F64_sub(u, bm)
						bn = base.F64_sub(base.F64_mul(o, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(u, ag), bm))
						bo = base.F64_sub(ag, bn)
						*(*float64)(unsafe.Add(a, uint32(l1))) = bo
						ah = bo
						ai = ag
						aj = bn
					} else {
						ah = af
						ai = u
						aj = bl
					}
				}
				*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ai, ah), aj)
				b = H
			}
		}
	} else {
		if aq&1048575 != 598523 {
			if 1073928572 < uint32(d) {
				if -1 < e {
					bp = base.F64_add(l0, float64(-3.1415926534682512))
					bq = float64(-1.2154201013012384e-10)
					br = base.F64_add(bp, bq)
					*(*float64)(unsafe.Add(a, uint32(l1))) = br
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(bp, br), bq)
					b = 2
				} else {
					aF = base.F64_add(l0, float64(3.1415926534682512))
					aG = float64(1.2154201013012384e-10)
					aH = base.F64_add(aF, aG)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aH
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aF, aH), aG)
					b = -2
				}
			} else {
				if e <= -1 {
					aC = base.F64_add(l0, float64(1.5707963267341256))
					aD = float64(6.077100506506192e-11)
					aE = base.F64_add(aC, aD)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aE
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aC, aE), aD)
					b = -1
				} else {
					az = base.F64_add(l0, float64(-1.5707963267341256))
					aA = float64(-6.077100506506192e-11)
					aB = base.F64_add(az, aA)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aB
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(az, aB), aA)
					b = 1
				}
			}
		} else {
			f = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
			A = base.I32_trunc_sat_f64_s(f)
			aw = base.F64_add(l0, base.F64_mul(f, float64(-1.5707963267341256)))
			ax = base.F64_mul(f, float64(6.077100506506192e-11))
			ay = base.F64_sub(aw, ax)
			if base.F64_lt(ay, float64(-0.7853981633974483)) == 0 {
				if base.F64_gt(ay, float64(0.7853981633974483)) == 0 {
					I = A
					q = f
					r = aw
					z = ax
				} else {
					K = base.F64_add(f, float64(1))
					I = A + 1
					q = K
					r = base.F64_add(l0, base.F64_mul(K, float64(-1.5707963267341256)))
					z = base.F64_mul(K, float64(6.077100506506192e-11))
				}
			} else {
				J = base.F64_add(f, float64(-1))
				I = A + -1
				q = J
				r = base.F64_add(l0, base.F64_mul(J, float64(-1.5707963267341256)))
				z = base.F64_mul(J, float64(6.077100506506192e-11))
			}
			ak = base.F64_sub(r, z)
			*(*float64)(unsafe.Add(a, uint32(l1))) = ak
			av = int32(uint32(d) >> 20)
			if av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ak))>>52))&2047 <= 16 {
				an = ak
				ao = r
				ap = z
			} else {
				bs = base.F64_mul(q, float64(6.077100506303966e-11))
				v = base.F64_sub(r, bs)
				bt = base.F64_sub(base.F64_mul(q, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(r, v), bs))
				al = base.F64_sub(v, bt)
				*(*float64)(unsafe.Add(a, uint32(l1))) = al
				if 50 <= av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(al))>>52))&2047 {
					bu = base.F64_mul(q, float64(2.0222662487111665e-21))
					am = base.F64_sub(v, bu)
					bv = base.F64_sub(base.F64_mul(q, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(v, am), bu))
					bw = base.F64_sub(am, bv)
					*(*float64)(unsafe.Add(a, uint32(l1))) = bw
					an = bw
					ao = am
					ap = bv
				} else {
					an = al
					ao = v
					ap = bt
				}
			}
			*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ao, an), ap)
			b = I
		}
	}
	m.G0 = c + 48
	return b
}
