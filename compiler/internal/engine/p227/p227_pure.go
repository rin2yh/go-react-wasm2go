package p227

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p226"
	"unsafe"
)

func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, b, ak, al, A, c, e, am, f, r, an, B, C, D, ao, ap int32
	var E, g, aq, h, s, ar, F, G, H, as, I, i, at, j, t, au int32
	var J, K, L, av, N, k, aw, l, u, ax, O, P, Q, ay, az, aA int32
	var R, n, aB, o, v, aC, S, T, U, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, V, p, aQ, q, w, aR, W, X, Y, aS int32
	var aT, aU, aV, aW int32
	var d, aX, aY, aZ, a0, Z, aa, a1, a2, a3, a4, a5, a6, a7, a8, ab int64
	var ac, a9, ba, bb, bc, x, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, ad, ae, bw, bx, by, bz, bA int64
	var bB, af, ag, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, y, z, ah, ai, ce, cf, cg int64
	var ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu float64
	aj = m.G0
	b = aj - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+752)) < 131073 {
		goto b
	}
	Fn8678(m, b+752)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto k
	}
	e = A
l:
	if e == 0 {
		f = A
		goto m
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = am
m:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + an
	C = r & 65535
	D = C << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	cj = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cj
n:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	Fn9881(m, b+736, b+496, b+480)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a4
	E = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto o
	}
	g = E
p:
	if g == 0 {
		h = E
		goto q
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aq
q:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + ar
	G = s & 65535
	H = G << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	cl = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cl
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	I = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a9 == 7 {
		goto s
	}
	i = I
t:
	if i == 0 {
		j = I
		goto u
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = at
u:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + au
	K = t & 65535
	L = K << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	cn = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cn
v:
	x = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bd
	if x == 0 {
		goto f
	}
	if x != 7 {
		goto w
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(co) == 0 {
		goto f
	}
w:
	N = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if be == 7 {
		goto x
	}
	k = N
y:
	if k == 0 {
		l = N
		goto z
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
z:
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + ax
	P = u & 65535
	Q = P << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	cq = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cq
A:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	Fn10157(m, b+640, b+416, 128016, 3328656)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	Fn9870(m, b+624, b+400, b+384, b+368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bs == 7 {
		goto B
	}
	n = R
C:
	if n == 0 {
		o = R
		goto D
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aB
D:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(v)>>16) != o {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	S = c + aC
	T = v & 65535
	U = T << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	cs = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cs
E:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	Fn10157(m, b+592, b+336, 128040, 3328800)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	Fn9874(m, b+576, b+320, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	ag = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	bC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	Fn9933(m, b+560, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	Fn10157(m, b+704, b+192, 137896, 3328872)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aI == 0 {
		goto F
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	Fn9166(m, b+688, b+176, 137896, b+160, 3328944, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bT
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK != 9 {
		goto G
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	Fn8798(m, b+560, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aN == 0 {
		goto I
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	Fn9166(m, b+560, b+112, 46304, b+96, 3329088, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	Fn9907(m, b+560, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	V = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 7 {
		goto J
	}
	p = V
K:
	if p == 0 {
		q = V
		goto L
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aQ
L:
	if q == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[7])))
	if int32(uint32(w)>>16) != q {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	W = c + aR
	X = w & 65535
	Y = X << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cb
	cu = *(*float64)(unsafe.Add(a, uint32(W+Y+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cu
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = z
	ah = 4681763941779505152
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		m.G0 = b + 2800
		return
	}
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(ci)
	goto l
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	Fn9162(m, b+560, b+512, 244960, 3328368)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(ck)
	goto p
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	Fn9162(m, b+560, b+464, 267784, 3328440)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(cm)
	goto t
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	Fn9162(m, b+560, b+448, 45304, 3328512)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto v
I:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	k = base.I32_trunc_sat_f64_u(cp)
	goto y
g:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	Fn9162(m, b+560, b+432, 262328, 3328584)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto A
B:
	n = base.I32_trunc_sat_f64_u(cr)
	goto C
h:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	Fn9162(m, b+560, b+352, 245536, 3328728)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto E
G:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	Fn10157(m, b+560, b+144, 46304, 3329016)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b1
	goto H
J:
	p = base.I32_trunc_sat_f64_u(ct)
	goto K
i:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	Fn9162(m, b+560, b+64, 245008, 3329160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, D, c, g, aq, h, s, ar, E, F, G, as int32
	var at, au, H, i, av, j, t, aw, I, J, K, ax, L, k, ay, l int32
	var u, az, N, O, P, aA, aB, aC, aD, aE, v, aF, e, aG, aH, aI int32
	var aJ, aK, aL, w, aM, x, aN, Q, aO, aP, aQ, aR, R, f, aS, n int32
	var y, aT, S, T, U, V, aU, aV, aW int32
	var d, aX, aY, aZ, a0, z, A, W, X, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, Y, bf, bg, bh, B, bi, Z, bj, bk int64
	var aa, bl, bm, bn, bo, bp, bq, br, bs, bt, ab, ac, ad, o, bu, bv int64
	var bw, bx, by, bz, ae, bA, bB, bC, C, bD, af, p, bE, bF, bG, bH int64
	var bI, ag, q, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ah, bS, bT, r int64
	var bU, bV, bW, bX, bY, bZ, ai, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aj, ak, al, ch, ci float64
	var cj, ck float64
	am = m.G0
	b = am - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+752)) < 131073 {
		goto c
	}
	Fn8678(m, b+752)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4684929710633779200
j:
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto k
	}
	g = D
l:
	if g == 0 {
		h = D
		goto m
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aq
m:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[8])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + ar
	F = s & 65535
	G = F << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aY
	b7 = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = b7
n:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	Fn10157(m, b+688, b+512, 433736, 4242768)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	Fn9870(m, b+736, b+496, b+480, b+464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto o
	}
	i = H
p:
	if i == 0 {
		j = H
		goto q
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = av
q:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[9])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + aw
	J = t & 65535
	K = J << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a6
	b9 = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = b9
r:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ba
	L = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto s
	}
	k = L
t:
	if k == 0 {
		l = L
		goto u
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ay
u:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[10])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + az
	O = u & 65535
	P = O << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bc
	cb = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = cb
v:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	if base.I32_wrap_i64(Y) != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cc = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aB = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cc))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aB)
	v = b + 688
g:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	cd = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_add(cd, float64(-1))
x:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	Fn9878(m, b+656, b+352, b+336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = c + l1
	br = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	ce = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ce
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	Fn10157(m, b+2800, b+320, 97528, 4242984)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	aH = Fn10129(m, b+304, 100008, 17)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aH)
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	Fn9870(m, b+2800, b+288, b+272, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	cf = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cf
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	Fn10157(m, b+2800, b+240, 146936, 4243056)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bA
	if base.I32_wrap_i64(ae) != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	cg = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cg))))
	aj = base.F64_convert_i32_u(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aj
	al = aj
z:
	w = base.F64_eq(al, float64(0))
h:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(w)
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	Fn9870(m, b+2800, b+208, b+192, b+176)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bI
	x = Fn10106(m, 0, 2)
	a = m.M
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	ch = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ch
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	Fn9870(m, b+576, b+160, b+144, b+128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	Q = 0
	Fn10112(m, x, Q, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+x))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(x)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aO == Q {
		goto A
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn9166(m, b+640, b+96, 146936, b+80, 4243128, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	ci = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ci
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	Fn9870(m, b+2800, b+64, b+48, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bY
	aR = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aR == 0 {
		goto B
	}
	R = 0
	cj = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bZ == 7 {
		goto C
	}
	f = R
D:
	if f == 0 {
		n = R
		goto E
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	n = aS
E:
	if n == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[11])))
	if int32(uint32(y)>>16) != n {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+680))
	aT = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	S = c + aT
	T = y & 65535
	U = 3
	V = T << (uint(U) % 32)
	ck = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(S+V+y&65528)+8)) = ck
	*(*uint8)(unsafe.Add(a, uint32(S+T+V&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(U) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	m.G0 = b + 2816
	return
a:
	return
k:
	g = base.I32_trunc_sat_f64_u(b6)
	goto l
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	Fn9162(m, b+2800, b+528, 469808, 4242696)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto n
o:
	i = base.I32_trunc_sat_f64_u(b8)
	goto p
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	Fn9162(m, b+2800, b+448, 469752, 4242840)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto r
s:
	k = base.I32_trunc_sat_f64_u(ca)
	goto t
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	Fn9162(m, b+2800, b+432, 469752, 4242912)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto v
w:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	Fn9872(m, b+2800, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bi
	if base.I32_wrap_i64(B) != 4 {
		goto F
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	Fn9070(m, b+672, 1, b+384, b+368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto x
F:
	if B == 1 {
		v = b + 688
		goto g
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	Fn9067(m, b+2800, b+400)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	v = b + 2800
	goto g
G:
	if base.I32_wrap_i64(C) != 1 {
		w = 0
		goto h
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(ak) == 0)
	goto h
y:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	Fn9872(m, b+2800, b+224)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bD
	ak = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if C != 1 {
		goto G
	}
	al = ak
	goto z
B:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	f = base.I32_trunc_sat_f64_u(cj)
	goto D
i:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn9166(m, b+2800, b+16, 469768, b, 4243200, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, aL, b, I, w, J, aM, aN, x, c, i, aO, j, y, aP, K int32
	var L, N, aQ, aR, O, P, z, k, aS, aT, aU, aV, f, Q, aW, l int32
	var R, S, n, aX, T, aY, aZ, a0, a1, U, o, a2, p, A, a3, V int32
	var W, X, a4, a5, Y, q, a6, r, B, a7, Z, aa, ab, a8, ac, g int32
	var a9, ad, ba, bb, bc, bd, be, bf, ae, af, bg, bh, ag, C, D, h int32
	var ah, bi, bj, ai, bk, aj, bl, ak, al, e, am, bm, bn, bo, bp, an int32
	var ao, s, bq, t, E, br, ap, aq, ar, bs, bt, bu, bv, bw, bx, by int32
	var bz, as, at, F, au, av, bA, G, bB, bC int32
	var d, bD, bE, bF, bG, bH, bI, aw, bJ, bK, bL, bM, bN, ax, bO, bP int64
	var bQ, bR, bS, ay, bT, bU, bV, bW, bX, bY, az, aA, bZ, b0, b1, b2 int64
	var b3, b4, aB, aC, aD, aE, b5, b6, b7, b8, b9, ca, cb, u, cc, cd int64
	var ce, cf, aF, aG, cg, ch, ci, cj, aH, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, aI, v, cv, cw, cx int64
	var cy, cz, cA, aJ, aK, cB, cC, cD, cE, cF, cG, cH float64
	_, _, _ = bh, bi, bo
	H = 0
	aL = m.G0
	b = aL - 2816
	m.G0 = b
	I = -1
	w = H
	J = H
n:
	if I == 1 {
		e = w
		am = J
		goto c
	}
	if 33030144 <= uint32(b+752) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+752)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = w
	Fn8678(m, b+752)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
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
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD == 7 {
		goto o
	}
	i = x
p:
	if i == 0 {
		j = x
		goto q
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aO
q:
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[12])))
	if int32(uint32(y)>>16) != j {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + aP
	L = y & 65535
	N = L << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bE
	cz = *(*float64)(unsafe.Add(a, uint32(K+N+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = cz
r:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	aR = 2
	O = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[14]))))
	z = O * 12
	k = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	if uint32(aS) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15]))) = k + P
	aT = *(*int32)(unsafe.Add(a, _consts[17]))
	aU = 72
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(k)>>4)))) = uint8(aU)
	f = k
t:
	Q = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aW + f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	R = c + f
	S = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = -536561674111000
	Fn9120(m, b+720, 2)
	a = m.M
	cA = *(*float64)(unsafe.Add(a, uint32(b)+720))
	n = c + base.I32_trunc_sat_f64_u(cA)
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4686830216482390016
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if T != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	aY = Fn10115(m, 292600)
	a = m.M
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = base.F64_convert_i32_u(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn9394(m, b+568, b+336, 2220288, b+320)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	Fn10112(m, f, 1, b+304)
	a = m.M
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(f)
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	Fn9870(m, b+552, b+288, b+272, b+256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	if 1 < uint64(ay+-1) {
		goto w
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+552))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto f
	}
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn9881(m, l0, b+112, b+96)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
h:
	m.G0 = b + 2816
	return
a:
	bz = int32(m.ExcTag)
	cx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bz == 0 {
		goto x
	}
	m.ExcPending = 1
y:
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if am != 0 {
		goto z
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = e
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn9881(m, b+456, b+80, b+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = 2
	bn = *(*int32)(unsafe.Add(a, _consts[19]))
	an = bn
A:
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = an + -1
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cg == 7 {
		goto B
	}
	s = ao
C:
	if s == 0 {
		t = ao
		goto D
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e+s)+6)))
	t = bq
D:
	if t == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+t<<2&28)+uint32(_consts[20])))
	if int32(uint32(E)>>16) != t {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+s)+12))
	ap = e + br
	aq = E & 65535
	ar = aq << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ch
	cH = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = cH
E:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	ck = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	if base.I32_wrap_i64(aH) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = e
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
o:
	i = base.I32_trunc_sat_f64_u(cy)
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	Fn9162(m, b+600, b+352, 245184, 3368544)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto r
s:
	aV = Fn10019(m, P, 72)
	a = m.M
	f = aV
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(T)
	goto v
f:
	U = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto G
	}
	o = U
H:
	if o == 0 {
		p = U
		goto I
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a2
I:
	if p == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[21])))
	if int32(uint32(A)>>16) != p {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + a3
	W = A & 65535
	X = W << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	cC = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = cC
J:
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	Fn10157(m, b+656, b+208, 263112, 3368688)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	Y = 0
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b1 == 7 {
		goto K
	}
	q = Y
L:
	if q == 0 {
		r = Y
		goto M
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a6
M:
	if r == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[22])))
	if int32(uint32(B)>>16) != r {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Z = c + a7
	aa = B & 65535
	ab = aa << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	cE = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = cE
N:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	ac = 2
	Fn9120(m, b+640, ac)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = c + base.I32_trunc_sat_f64_u(cF)
	a9 = 1793
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(a9)
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aD
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if ad != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	ba = Fn10115(m, 292624)
	a = m.M
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = base.F64_convert_i32_u(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn9394(m, b+488, b+176, 2220360, b+160)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
P:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if bc != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
w:
	if ay == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	a1 = Fn10003(m, b+240)
	a = m.M
	if a1 == 0 {
		goto g
	}
	goto f
G:
	o = base.I32_trunc_sat_f64_u(cB)
	goto H
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	Fn9162(m, b+536, b+224, 245536, 3368616)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto J
K:
	q = base.I32_trunc_sat_f64_u(cD)
	goto L
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	Fn9162(m, b+520, b+192, 245536, 3368760)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ad)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	Fn9166(m, b+472, b+144, 263112, b+128, 3368832, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	ae = *(*int32)(unsafe.Add(a, _consts[19]))
	af = ae + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = af
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = bf
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
	if ae < bg {
		aj = af
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = c
	bh = 0
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	C = *(*int32)(unsafe.Add(a, _consts[24]))
	if ag <= C {
		ah = C
		goto R
	}
	D = C
S:
	if D != 0 {
		goto T
	}
	h = 8
U:
	if h < ag {
		D = h
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = h
	ah = h
R:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = Fn8674(m, bj, ah*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = ai
	if ai != 0 {
		goto V
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bl = *(*int32)(unsafe.Add(a, _consts[25]))
	ak = bl + aj*164 + -164
	al = b + 372
	if al == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	e = c
	am = 0
	goto c
V:
	bk = *(*int32)(unsafe.Add(a, _consts[19]))
	aj = bk
	goto l
T:
	h = D << 1
	goto U
W:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	aF = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = 1
	an = bp
	goto A
B:
	s = base.I32_trunc_sat_f64_u(cG)
	goto C
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = e
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	Fn9162(m, b+408, b+48, 245536, 3368904)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = e
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	Fn9166(m, b+392, b+32, 263112, b+16, 3368976, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cq
	bv = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if bv != 1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = e
	cr = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	Fn10015(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
X:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if bx == 2 {
		ct = *(*int64)(unsafe.Add(a, uint32(b)+624))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
		cu = *(*int64)(unsafe.Add(a, uint32(b)+616))
		*(*int64)(unsafe.Add(a, uint32(l0))) = cu
		goto h
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto h
x:
	as = int32(cx)
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	au = b + 372
	av = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if av == 0 {
		goto m
	}
	if au == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if bA == au {
		goto Y
	}
	G = 0
Z:
	if G != 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(b)+2812))
		I = G
		w = bB
		J = at
		goto n
	}
	Fn66(m, F, at)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	G = av
	goto Z
}
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, w, x, v, l, ar, as, at, au, i, y int32
	var av, n, aw, d, j, ax, ay, o, az, z, aA, aB, p, aC, A, aD int32
	var aE, B, g, aF, C, aG, aH, aI, aJ, aK, aL, aM, aN, q, aO, D int32
	var aP, aQ, r, aR, E, aS, aT, F, h, aU, G, aV, aW, H, k, aX int32
	var I, aY, aZ, s, a0, J, a1, a2 int32
	var c, K, a3, t, L, N, a4, a5, a6, O, a7, a8, a9, ba, P, bb int64
	var bc, bd, be, Q, bf, bg, bh, bi, bj, R, bk, bl, S, bm, T, e int64
	var bn, U, bo, V, u, W, f, X, Y, Z, bp, bq, aa, br, bs, bt int64
	var bu, ab, bv, bw, bx, by, ac, bz, bA, bB, bC, bD, ad, bE, bF, bG int64
	var bH, ae, bI, bJ, bK int64
	var bL, bM, af, ag, bN, ah, ai, bO, bP, bQ, bR, bS, aj, ak, bT, al float64
	var bU float64
	am = m.G0
	b = am - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+1024)) < 131073 {
		goto b
	}
	Fn8678(m, b+1024)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
e:
	aq = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[14]))))
	v = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	if uint32(ar) <= uint32(l) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))) = l + x
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	at = 72
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(l)>>4)))) = uint8(at)
	i = l
g:
	y = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	n = av + i
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	aw = Fn10115(m, 130544)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = d + l1
	bL = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bL
	K = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	Fn10157(m, b+992, b+536, 129072, 2707872)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	L = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	Fn9870(m, b+864, b+520, b+504, b+488)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+864))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	Fn9120(m, b+976, 2)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+976))
	o = d + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = bM
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(az)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if z != 0 {
		goto h
	}
	aA = Fn10115(m, 130568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aA)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	Fn9394(m, b+864, b+472, 2104512, b+456)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+984))
	Fn9120(m, b+960, 2)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+960))
	p = d + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = af
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aC)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if A != 0 {
		goto j
	}
	aD = Fn10115(m, 130600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aD)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	bb = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn9394(m, b+864, b+440, 2104584, b+424)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	be = *(*int64)(unsafe.Add(a, uint32(b)+968))
	B = 3
	Fn9120(m, b+944, B)
	a = m.M
	bN = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = d + base.I32_trunc_sat_f64_u(bN)
	aF = 18627
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aF)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4683706229069971456
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ag
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if C != 0 {
		goto l
	}
	aG = Fn10115(m, 130640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aG)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	Fn9394(m, b+864, b+408, 2104656, b+392)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	Fn10112(m, i, 0, b+376)
	a = m.M
	aI = Fn10115(m, 130696)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(R+-1) {
		goto n
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto c
	}
d:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	bQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	bo = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	Fn10157(m, b+864, b+280, 129072, 2708016)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bR
	V = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	W = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	X = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	Y = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	Z = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	Fn9924(m, b+864, b+264, b+248, b+232, b+216, b+200, b+184)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
o:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn9120(m, b+928, 2)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(b)+928))
	q = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = bS
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aO)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if D != 0 {
		goto p
	}
	aP = Fn10115(m, 130720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = base.F64_convert_i32_u(aP)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	br = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	Fn9394(m, b+864, b+168, 2104728, b+152)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
q:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	Fn9120(m, b+912, 2)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, uint32(b)+912))
	r = d + base.I32_trunc_sat_f64_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = aj
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aR)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if E != 0 {
		goto r
	}
	aS = Fn10115(m, 130744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = base.F64_convert_i32_u(aS)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	Fn9394(m, b+864, b+136, 2104800, b+120)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
s:
	by = *(*int64)(unsafe.Add(a, uint32(b)+920))
	F = 3
	Fn9120(m, b+896, F)
	a = m.M
	bT = *(*float64)(unsafe.Add(a, uint32(b)+896))
	h = d + base.I32_trunc_sat_f64_u(bT)
	aU = 18627
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683716674430435328
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(aI)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = ak
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if G != 0 {
		goto t
	}
	aV = Fn10115(m, 130768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = base.F64_convert_i32_u(aV)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	bz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	Fn9394(m, b+864, b+104, 2104872, b+88)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
u:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	Fn10112(m, i, 1, b+72)
	a = m.M
	H = 2
	Fn9120(m, b+880, H)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+880))
	k = d + base.I32_trunc_sat_f64_u(al)
	aX = 18627
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aX)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4683706229069971456
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if I != 0 {
		goto v
	}
	aY = Fn10115(m, 130848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(aY)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	bE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	Fn9394(m, b+864, b+56, 2104944, b+40)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
w:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	Fn9120(m, l0, 2)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(l0)))
	s = d + base.I32_trunc_sat_f64_u(bU)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = al
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(a0)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if J != 0 {
		goto x
	}
	a1 = Fn10115(m, 130880)
	a = m.M
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = base.F64_convert_i32_u(a1)
	bI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	Fn9394(m, b+864, b+24, 2105016, b+8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
y:
	m.G0 = b + 3072
	return
a:
	return
f:
	au = Fn10019(m, x, 72)
	a = m.M
	i = au
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(z)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(A)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(C)
	goto m
c:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	bO = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	bm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	Fn10157(m, b+864, b+344, 129072, 2707944)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bP
	T = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = -536561674247920
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = -536561674256632
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = -536561674252656
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = -536561674252448
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -536561674252480
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	Fn9895(m, b+864, b+328, b+312, b+296, 5, b+712)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto o
n:
	if R == 0 {
		goto d
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	aJ = Fn10003(m, b+360)
	a = m.M
	if aJ == 0 {
		goto d
	}
	goto c
p:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(D)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(E)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(G)
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(J)
	goto y
}
func Fn1343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, b, az, aA, B, c, h, aB, i, s, aC, C, D, E, aD, aE int32
	var aF, F, j, aG, k, t, aH, G, H, I, aI, aJ, aK, J, aL, u int32
	var v, K, w, x, L, e, N, aM, aN, O, aO, aP, aQ, aR, P, aS int32
	var aT, Q, l, aU, n, y, aV, R, S, T, aW, aX, U, o, aY, p int32
	var z, aZ, V, W, X, a0, a1, a2, a3, a4, q, a5, r, A, a6, Y int32
	var Z, aa, a7, a8 int32
	var d, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, ab, ac, bt, bu, bv, bw, ad, ae, bx, af, by int64
	var bz, bA, bB, bC, f, bD, bE, bF, bG, g, ag, ah, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, ai, aj, bQ, bR, bS, bT, bU, bV, bW, bX, ak int64
	var al, bY, bZ, am, an, b0, b1, b2, b3, b4, b5, ao, ap, aq, b6, ar int64
	var b7, as, at, b8, b9, ca, cb, cc, au, av, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, aw, ax, co, cp, cq, cr, cs float64
	ay = m.G0
	b = ay - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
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
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto o
	}
	h = B
p:
	if h == 0 {
		i = B
		goto q
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aB
q:
	if i == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[36])))
	if int32(uint32(s)>>16) != i {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + aC
	D = s & 65535
	E = D << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bc
	ci = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ci
r:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	Fn10157(m, b+528, b+400, 166336, 3973992)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	Fn9870(m, b+464, b+384, b+368, b+352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto s
	}
	j = F
t:
	if j == 0 {
		k = F
		goto u
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aG
u:
	if k == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[37])))
	if int32(uint32(t)>>16) != k {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + aH
	H = t & 65535
	I = H << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	ck = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ck
v:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	Fn9881(m, b+464, b+320, b+304)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	Fn10157(m, b+576, b+288, 164720, 3974136)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bx
	J = 0
	af = ae & 4294967295
	if af == 72 {
		u = J
		goto w
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	Fn9115(m, b+544, b+272)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	Fn10116(m, b+256)
	a = m.M
	cl = *(*float64)(unsafe.Add(a, uint32(b)+544))
	u = base.I32_trunc_sat_f64_u(cl)
w:
	v = c + u
	cm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	K = base.I32_trunc_sat_f64_u(cm)
	w = c + K
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto x
	}
	x = 0
y:
	L = c + x
	e = J
z:
	if af != 72 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N <= e {
		goto b
	}
	if uint32(N) <= uint32(e) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aM) <= uint32(e) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+aN+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
d:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	if base.I32_wrap_i64(aq) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(K)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	Fn9424(m, b+496, b+64, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
C:
	q = e + 1
e:
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b9
	if x != 0 {
		goto D
	}
	r = 0
E:
	if r == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+3974208+r<<2&28)))
	if int32(uint32(A)>>16) != r {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Y = c + a6
	Z = A & 65535
	aa = Z << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ca
	cs = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cs
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	Fn9870(m, b+464, b+32, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		e = q
		goto z
	}
a:
	return
o:
	h = base.I32_trunc_sat_f64_u(ch)
	goto p
i:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	Fn9162(m, b+464, b+416, 443768, 3973920)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(cj)
	goto t
j:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	Fn9162(m, b+464, b+336, 444304, 3974064)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto v
x:
	x = base.I32_trunc_sat_f64_u(cn)
	goto y
c:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	goto d
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bJ != 0 {
		goto F
	}
	if u == 0 {
		goto G
	}
F:
	Fn10117(m)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bL
	Fn9116(m, b+464, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
G:
	Q = 0
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto H
	}
	l = Q
I:
	if l == 0 {
		n = Q
		goto J
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aU
J:
	if n == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[38])))
	if int32(uint32(y)>>16) != n {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + aV
	S = y & 65535
	T = S << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	cp = *(*float64)(unsafe.Add(a, uint32(R+T+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cp
K:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	Fn9881(m, b+464, b+176, b+160)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	U = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 7 {
		goto L
	}
	o = U
M:
	if o == 0 {
		p = U
		goto N
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aY
N:
	if p == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[39])))
	if int32(uint32(z)>>16) != p {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + aZ
	W = z & 65535
	X = W << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bV
	cr = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cr
O:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	Fn10157(m, b+464, b+128, 166360, 3974424)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	Fn9870(m, b+464, b+112, b+96, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 0 {
		goto P
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
Q:
	m.G0 = b + 2640
	return
A:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn9207(m, b+464, b+240)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aP) < 3 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aQ) <= 2 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aR)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(ah+-1) {
		goto S
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		q = e
		goto e
	}
	goto b
B:
	if f&4398046511104 != 0 {
		O = b + 464
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
f:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	goto g
R:
	if g&4398046511104 != 0 {
		P = b + 432
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
S:
	if ah == 0 {
		q = e
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	aS = Fn10003(m, b+224)
	a = m.M
	if aS == 0 {
		q = e
		goto e
	}
	goto b
H:
	l = base.I32_trunc_sat_f64_u(co)
	goto I
m:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	Fn9162(m, b+464, b+192, 444320, 3974280)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto K
L:
	o = base.I32_trunc_sat_f64_u(cq)
	goto M
n:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	Fn9162(m, b+464, b+144, 443768, 3974352)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto O
P:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto Q
D:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	r = a5
	goto E
k:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	Fn9162(m, b+464, b+48, 443768, 3974208)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var an, a, ao, ap, aq, ar, as, at, au, av, h, aw, ax, o, ay, az int32
	var p, aA, aB, aC, aD, aE, q, aF, aG, r, aH, aI, s, aJ, t, u int32
	var i, e, aK, aL, aM, aN, d, v, aO, f, w, aP int32
	var c, x, aQ, aR, y, z, aS, aT, A, B, aU, aV, aW, C, aX, aY int64
	var D, E, F, G, aZ, a0, a1, a2, a3, H, I, J, K, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, L, N, O, bc, bd, be, bf, j, P, bg, bh int64
	var Q, R, bi, bj, bk, S, T, bl, bm, bn, k, bo, bp, l, bq, n int64
	var br, U, V, W, bs, bt, bu, bv, bw, bx, by, bz, X, Y, Z, bA int64
	var bB, bC, bD, bE, bF, bG, bH, aa, ab, ac, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, g, b3, b4, ad, ae, b5, b6, af, b7, ag, ah, ai, aj float64
	var ak, al, am, b8, b9, ca float64
	an = m.G0
	a = an - 2976
	m.G0 = a
	if 33030144 <= uint32(a+928) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ao-(a+928)) < 131073 {
		goto b
	}
	Fn8678(m, a+928)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	Fn9878(m, a+912, a+576, a+560)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = z
	aS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = y
	Fn9878(m, a+896, a+544, a+528)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = A
	B = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = B
	aU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = A
	Fn9878(m, a+880, a+512, a+496)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if aW != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+912))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_add(b0, float64(16))
	h = a + 816
c:
	b2 = *(*float64)(unsafe.Add(b, uint32(h)))
	H = 1
	g = base.F64_div(b2, float64(116))
e:
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = g
	I = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if base.I32_wrap_i64(I) != 4 {
		goto f
	}
	J = 4647503709213818880
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = K
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = K
	Fn9070(m, a+736, 3, a+384, a+368)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a7
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+816))
	ad = b3
g:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	ba = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bb
	ae = base.F64_add(g, ad)
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = ae
	L = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if base.I32_wrap_i64(L) != 4 {
		goto h
	}
	N = 4641240890982006784
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = O
	bc = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = O
	Fn9070(m, a+736, 3, a+336, a+320)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+736))
	af = b5
i:
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = j
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+816))
	ag = base.F64_sub(b7, af)
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = ag
	P = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = j
	bg = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	Fn9473(m, a+736, a+304, a+288)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	bi = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+744))
	ah = *(*float64)(unsafe.Add(b, uint32(a)+736))
	Fn9473(m, a+736, a+272, a+256)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = S
	T = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	bl = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+744))
	ai = *(*float64)(unsafe.Add(b, uint32(a)+736))
	Fn9473(m, a+736, a+240, a+224)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if base.F64_gt(ah, float64(0.008856)) != 0 {
		k = bk
		aj = ah
		goto j
	}
	k = 1
	aj = base.F64_div(base.F64_add(g, float64(-0.13793103448275862)), float64(7.787))
j:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+744))
	ak = *(*float64)(unsafe.Add(b, uint32(a)+736))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = k
	bp = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bp
	if base.F64_gt(ai, float64(0.008856)) != 0 {
		l = bn
		al = ai
		goto k
	}
	l = 1
	al = base.F64_div(base.F64_add(ae, float64(-0.13793103448275862)), float64(7.787))
k:
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = l
	bq = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bq
	if base.F64_gt(ak, float64(0.008856)) != 0 {
		am = ak
		n = bo
		goto l
	}
	am = base.F64_div(base.F64_add(ag, float64(-0.13793103448275862)), float64(7.787))
	n = 1
l:
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = n
	br = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = br
	U = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if base.I32_wrap_i64(U) != 4 {
		goto m
	}
	V = 4636388754964724318
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = W
	bs = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = W
	Fn9070(m, a+736, 2, a+192, a+176)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bv
n:
	by = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bz
	X = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if base.I32_wrap_i64(X) != 4 {
		goto o
	}
	Y = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Z
	bA = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	Fn9070(m, a+736, 2, a+144, a+128)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bD
p:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bH
	aa = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if base.I32_wrap_i64(aa) != 4 {
		goto q
	}
	ab = 4637362376909166477
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ab
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ac
	bI = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	Fn9070(m, a+736, 2, a+96, a+80)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bL
r:
	aJ = 3
	t = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(t<<1)+uint32(_consts[14]))))
	i = t * 12
	e = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[15])))
	aK = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[16])))
	if uint32(aK) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[15]))) = e + u
	aL = *(*int32)(unsafe.Add(b, _consts[17]))
	aM = 72
	*(*uint8)(unsafe.Add(b, uint32(aL+int32(uint32(e)>>4)))) = uint8(aM)
	d = e
t:
	v = 0
	aO = *(*int32)(unsafe.Add(b, _consts[0]))
	f = aO + d
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = aJ
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(f))) = v
	bO = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bP
	w = 0
	Fn10109(m, d, w, a+64)
	b = m.M
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bR
	Fn10109(m, d, 1, a+48)
	b = m.M
	bS = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bT
	Fn10109(m, d, 2, a+32)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(d)
	aP = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aP == w {
		goto u
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bX
	Fn10004(m, l0, a+16, a)
	b = m.M
v:
	m.G0 = a + 2976
	return
a:
	return
d:
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = C
	aX = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aY
	D = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = C
	Fn9558(m, a+816, a+480, a+464)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if base.I32_wrap_i64(E) != 4 {
		goto w
	}
	F = 4637863191261478912
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = G
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = G
	Fn9070(m, a+736, 3, a+432, a+416)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+736))
	H = a1
	g = b1
	goto e
w:
	if E == 1 {
		h = a + 816
		goto c
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a3
	Fn9067(m, a+736, a+448)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = a + 736
	goto c
f:
	if I == 1 {
		o = a + 896
		goto x
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a9
	Fn9067(m, a+736, a+400)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = a + 736
x:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	b4 = *(*float64)(unsafe.Add(b, uint32(o)))
	ad = base.F64_div(b4, float64(500))
	goto g
h:
	if L == 1 {
		p = a + 880
		goto y
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bf
	Fn9067(m, a+736, a+352)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = a + 736
y:
	b6 = *(*float64)(unsafe.Add(b, uint32(p)))
	af = base.F64_div(b6, float64(200))
	goto i
m:
	if U == 1 {
		q = a + 864
		goto z
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bx
	Fn9067(m, a+736, a+208)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	q = a + 736
z:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	b8 = *(*float64)(unsafe.Add(b, uint32(q)))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_mul(b8, float64(95.047))
	goto n
o:
	if X == 1 {
		r = a + 848
		goto A
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bF
	Fn9067(m, a+736, a+160)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	r = a + 736
A:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	b9 = *(*float64)(unsafe.Add(b, uint32(r)))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_mul(b9, float64(100))
	goto p
q:
	if aa == 1 {
		s = a + 832
		goto B
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bN
	Fn9067(m, a+736, a+112)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = a + 736
B:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	ca = *(*float64)(unsafe.Add(b, uint32(s)))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_mul(ca, float64(108.883))
	goto r
s:
	aN = Fn10019(m, u, 72)
	b = m.M
	d = aN
	goto t
u:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bZ
	goto v
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aa, a, ab, ac, ad, ae, af, f, d, ag, ah, g, e, ai, aj, ak int32
	var al, am, an, ao, h, ap, aq, ar, i, as, at, au, j, av, aw, ax int32
	var ay, az, aA, aB, k, aC, aD int32
	var c, l, aE, aF, n, o, aG, aH, p, q, aI, aJ, r, s, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, t, u, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var v, a0, a1, a2, a3, a4, w, x, a5, a6, y, z, A, a7, a8, a9 int64
	var ba, B, bb, C, D, E, bc, bd, be, bf, F, bg, G, H, I, bh int64
	var bi, bj, bk, J, bl, bm, bn, bo, bp, bq, br, K, bs, bt, bu, bv int64
	var bw, L, N, bx, by, O, P, Q, bz, bA, bB, bC, R, bD, bE, bF int64
	var bG, bH, bI, bJ int64
	var S, T, U, V, bK, bL, bM, W, bN, bO, bP, X, bQ, bR, bS, Y float64
	var bT, bU, bV, bW, Z, bX float64
	aa = m.G0
	a = aa - 3008
	m.G0 = a
	if 33030144 <= uint32(a+944) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ab-(a+944)) < 131073 {
		goto f
	}
	Fn8678(m, a+944)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	c = 0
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
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	aE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	Fn9878(m, a+928, a+656, a+640)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = n
	o = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = o
	aG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = n
	Fn9878(m, a+912, a+624, a+608)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = p
	q = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = q
	aI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = p
	Fn9878(m, a+896, a+592, a+576)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+928))
	r = *(*int64)(unsafe.Add(b, uint32(a)+920))
	T = *(*float64)(unsafe.Add(b, uint32(a)+912))
	s = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if s != 1 {
		goto j
	}
	if r != 1 {
		goto b
	}
	if base.F64_eq(S, T) != 0 {
		goto d
	}
b:
	y = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if base.I32_wrap_i64(y) != 4 {
		goto k
	}
	z = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = z
	A = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = A
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	Fn9070(m, a+2992, 3, a+192, a+176)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	W = bL
l:
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_mul(W, float64(5))
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = B
	bb = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bb
	Fn9419(m, a+2992, a+160)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	C = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if base.I32_wrap_i64(C) != 4 {
		goto m
	}
	D = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = D
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = E
	bc = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	Fn9070(m, a+2992, 3, a+128, a+112)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	X = bO
n:
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_mul(X, float64(5))
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	bg = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bg
	Fn9419(m, a+2992, a+96)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	G = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if base.I32_wrap_i64(G) != 4 {
		goto o
	}
	H = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = H
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = I
	bh = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	Fn9070(m, a+2992, 3, a+64, a+48)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	Y = bR
p:
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_mul(Y, float64(5))
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	bl = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bl
	Fn9419(m, a+2992, a+32)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	bT = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_add(base.F64_add(base.F64_mul(bQ, float64(6)), base.F64_add(base.F64_mul(bN, float64(36)), float64(16))), bT)
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aw == 0 {
		goto q
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bp
	Fn10004(m, l0, a+16, a)
	b = m.M
c:
	m.G0 = a + 3008
	return
a:
	return
g:
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = 4642929740842270720
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = K
	bs = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if bs != K {
		goto r
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.F64_gt(bU, float64(248)) != 0 {
		goto h
	}
s:
	O = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if base.I32_wrap_i64(O) != 4 {
		goto t
	}
	P = 4620693217682128896
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = P
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Q
	bz = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = Q
	Fn9070(m, a+2992, 1, a+352, a+336)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	Z = bV
u:
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_mul(base.F64_div(Z, float64(247)), float64(24))
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = R
	bD = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bD
	Fn9419(m, a+2992, a+320)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	bX = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_add(bX, float64(232))
	aD = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aD == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bH
	Fn10004(m, l0, a+304, a+288)
	b = m.M
	goto c
d:
	U = *(*float64)(unsafe.Add(b, uint32(a)+912))
	t = *(*int64)(unsafe.Add(b, uint32(a)+904))
	V = *(*float64)(unsafe.Add(b, uint32(a)+896))
	u = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if u != 1 {
		goto w
	}
	if t != 1 {
		goto b
	}
	if base.F64_eq(U, V) != 0 {
		goto e
	}
	goto b
j:
	f = base.I32_wrap_i64(r)
	d = base.I32_wrap_i64(s)
	if d&-129 != 67 {
		goto x
	}
	if f&-129 == 67 {
		goto y
	}
x:
	if d != f {
		goto b
	}
	if d != 4 {
		goto z
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aN
	ag = Fn10146(m, a+560, a+544)
	b = m.M
	if ag == 0 {
		goto d
	}
	goto b
z:
	if base.I32_trunc_sat_f64_u(S) != base.I32_trunc_sat_f64_u(T) {
		goto b
	}
	goto d
y:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aR
	ah = Fn10130(m, a+528, a+512)
	b = m.M
	if ah == 0 {
		goto b
	}
	goto d
e:
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = 4620693217682128896
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = v
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if a0 != v {
		goto A
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.F64_lt(bK, float64(8)) != 0 {
		goto i
	}
	goto g
w:
	g = base.I32_wrap_i64(t)
	e = base.I32_wrap_i64(u)
	if e&-129 != 67 {
		goto B
	}
	if g&-129 == 67 {
		goto C
	}
B:
	if e != g {
		goto b
	}
	if e != 4 {
		goto D
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aV
	ai = Fn10146(m, a+496, a+480)
	b = m.M
	if ai == 0 {
		goto e
	}
	goto b
C:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aZ
	aj = Fn10130(m, a+464, a+448)
	b = m.M
	if aj == 0 {
		goto b
	}
	goto e
D:
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(V) {
		goto e
	}
	goto b
i:
	am = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if am == 0 {
		goto E
	}
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = w
	x = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = w
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a6
	Fn10004(m, l0, a+240, a+224)
	b = m.M
	goto c
A:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a4
	ak = Fn10149(m, a+432, a+416)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto g
	}
	goto i
E:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4625196817309499392
	goto c
k:
	if y == 1 {
		h = a + 928
		goto F
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ba
	Fn9067(m, a+2992, a+208)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = a + 2992
F:
	bM = *(*float64)(unsafe.Add(b, uint32(h)))
	W = base.F64_div(bM, float64(255))
	goto l
m:
	if C == 1 {
		i = a + 912
		goto G
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bf
	Fn9067(m, a+2992, a+144)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = a + 2992
G:
	bP = *(*float64)(unsafe.Add(b, uint32(i)))
	X = base.F64_div(bP, float64(255))
	goto n
o:
	if G == 1 {
		j = a + 896
		goto H
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bk
	Fn9067(m, a+2992, a+80)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = a + 2992
H:
	bS = *(*float64)(unsafe.Add(b, uint32(j)))
	Y = base.F64_div(bS, float64(255))
	goto p
q:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(l0))) = br
	goto c
h:
	az = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if az == 0 {
		goto I
	}
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = L
	N = 4642331606516760576
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = L
	bx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = by
	Fn10004(m, l0, a+272, a+256)
	b = m.M
	goto c
r:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bw
	ax = Fn10149(m, a+400, a+384)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 1 {
		goto s
	}
	goto h
I:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4642331606516760576
	goto c
t:
	if O == 1 {
		k = a + 928
		goto J
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bC
	Fn9067(m, a+2992, a+368)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = a + 2992
J:
	bW = *(*float64)(unsafe.Add(b, uint32(k)))
	Z = base.F64_add(bW, float64(-8))
	goto u
v:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bJ
	goto c
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, p, q, r, s int32
	var c, e, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, f, J, K, L int64
	var N, g float64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = N
	if e != 6 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn8974(m, b+192, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[41]))
	if p != 0 {
		g = float64(87832)
		goto e
	}
	q = Fn9365(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = base.F64_convert_i32_u(q)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	Fn9043(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn10157(m, b+176, b+144, 26152, 6244296)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn9876(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, b, aB, aC, aD, aE, E, c, e, aF, f, w, aG, F, G, H int32
	var aH, aI, I, g, aJ, h, x, aK, J, K, L, aL, aM, N, i, aN int32
	var j, y, aO, O, P, Q, aP, aQ, R, k, aR, l, z, aS, S, T int32
	var U, aT, V, n, aU, o, A, aV, W, X, Y, aW, aX, aY, aZ, Z int32
	var p, a0, q, B, a1, aa, ab, ac, a2, a3, ad, r, a4, s, C, a5 int32
	var ae, af, ag, a6, a7, ah, t, a8, u, D, a9, ai, aj, ak, ba, bb int32
	var bc, bd, be int32
	var d, bf, bg, bh, bi, al, am, bj, bk, bl, bm, bn, bo, an, ao, ap int64
	var aq, bp, bq, br, bs, ar, as, at, au, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, av, aw, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, v, bP, bQ, bR, bS, bT, bU, ax, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, ay, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var az, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB float64
	aA = m.G0
	b = aA - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aB-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aE != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
m:
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto n
	}
	e = E
o:
	if e == 0 {
		f = E
		goto p
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aF
p:
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[42])))
	if int32(uint32(w)>>16) != f {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	F = c + aG
	G = w & 65535
	H = G << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	cn = *(*float64)(unsafe.Add(a, uint32(F+H+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cn
q:
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	Fn10157(m, b+496, b+368, 263632, 3583032)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	I = 0
	co = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto r
	}
	g = I
s:
	if g == 0 {
		h = I
		goto t
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aJ
t:
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[43])))
	if int32(uint32(x)>>16) != h {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	J = c + aK
	K = x & 65535
	L = K << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	cp = *(*float64)(unsafe.Add(a, uint32(J+L+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cp
u:
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	Fn10157(m, b+416, b+336, 263664, 3583176)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	N = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto v
	}
	i = N
w:
	if i == 0 {
		j = N
		goto x
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aN
x:
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[44])))
	if int32(uint32(y)>>16) != j {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	O = c + aO
	P = y & 65535
	Q = P << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	cr = *(*float64)(unsafe.Add(a, uint32(O+Q+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cr
y:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	Fn10157(m, b+416, b+304, 263048, 3583320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	R = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bv == 7 {
		goto z
	}
	k = R
A:
	if k == 0 {
		l = R
		goto B
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aR
B:
	if l == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[45])))
	if int32(uint32(z)>>16) != l {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	S = c + aS
	T = z & 65535
	U = T << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	ct = *(*float64)(unsafe.Add(a, uint32(S+U+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ct
C:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	V = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto D
	}
	n = V
E:
	if n == 0 {
		o = V
		goto F
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aU
F:
	if o == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[46])))
	if int32(uint32(A)>>16) != o {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	W = c + aV
	X = A & 65535
	Y = X << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	cv = *(*float64)(unsafe.Add(a, uint32(W+Y+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cv
G:
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn10157(m, b+432, b+256, 128016, 3583536)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	Fn9933(m, b+416, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn9881(m, l0, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bR == 7 {
		goto H
	}
	p = Z
I:
	if p == 0 {
		q = Z
		goto J
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a0
J:
	if q == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[47])))
	if int32(uint32(B)>>16) != q {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aa = c + a1
	ab = B & 65535
	ac = ab << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	cx = *(*float64)(unsafe.Add(a, uint32(aa+ac+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cx
K:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	bV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	if base.I32_wrap_i64(ax) == 0 {
		goto L
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bZ
	Fn9166(m, b+416, b+112, 263048, b+96, 3583680, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b1
	ad = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 7 {
		goto M
	}
	r = ad
N:
	if r == 0 {
		s = ad
		goto O
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a4
O:
	if s == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[48])))
	if int32(uint32(C)>>16) != s {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ae = c + a5
	af = C & 65535
	ag = af << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	cz = *(*float64)(unsafe.Add(a, uint32(ae+ag+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cz
P:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	if base.I32_wrap_i64(ay) == 0 {
		goto Q
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn9166(m, b+416, b+64, 263632, b+48, 3583824, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	ah = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto R
	}
	t = ah
S:
	if t == 0 {
		u = ah
		goto T
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = a8
T:
	if u == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[49])))
	if int32(uint32(D)>>16) != u {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ai = c + a9
	aj = D & 65535
	ak = aj << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	cB = *(*float64)(unsafe.Add(a, uint32(ai+ak+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cB
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	ch = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ch
	if base.I32_wrap_i64(az) == 0 {
		goto U
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn9166(m, b+416, b+16, 263664, b, 3583968, 1)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		m.G0 = b + 2592
		return
	}
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(cm)
	goto o
c:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	Fn9162(m, b+416, b+384, 245536, 3582960)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto q
r:
	g = base.I32_trunc_sat_f64_u(co)
	goto s
d:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	Fn9162(m, b+416, b+352, 245536, 3583104)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto u
v:
	i = base.I32_trunc_sat_f64_u(cq)
	goto w
e:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	Fn9162(m, b+416, b+320, 245536, 3583248)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto y
z:
	k = base.I32_trunc_sat_f64_u(cs)
	goto A
f:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	Fn9162(m, b+416, b+288, 309408, 3583392)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto C
D:
	n = base.I32_trunc_sat_f64_u(cu)
	goto E
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	Fn9162(m, b+416, b+272, 245536, 3583464)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto G
H:
	p = base.I32_trunc_sat_f64_u(cw)
	goto I
h:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	Fn9162(m, b+416, b+128, 245536, 3583608)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto K
U:
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	r = base.I32_trunc_sat_f64_u(cy)
	goto N
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	Fn9162(m, b+416, b+80, 245536, 3583752)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto P
R:
	t = base.I32_trunc_sat_f64_u(cA)
	goto S
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	Fn9162(m, b+416, b+32, 245536, 3583896)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn2848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, A, e, f, aA, g, r, aB, B, C, D int32
	var aC, aD, aE, c, E, h, aF, i, s, aG, F, G, H, aH, aI, aJ int32
	var aK, aL, I, j, aM, k, t, aN, J, K, L, aO, aP, N, l, aQ int32
	var n, u, aR, O, P, Q, aS, aT, aU, aV, v, w, o, aW, p, x int32
	var aX, R, S, T, aY, aZ, U, a0, a1, a2, a3 int32
	var d, V, a4, a5, a6, a7, a8, a9, W, X, ba, bb, Y, bc, bd, be int64
	var bf, bg, bh, bi, bj, Z, aa, ab, ac, bk, bl, bm, bn, bo, bp, ad int64
	var ae, bq, br, bs, bt, bu, bv, bw, y, bx, by, bz, bA, bB, bC, bD int64
	var bE, af, ag, ah, ai, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aj int64
	var ak, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, al int64
	var am, an, ao, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var ap, aq, cd, ce, z, ar, as, cf, cg, ch, at, au, ci, cj, ck, cl float64
	var cm, cn, q float64
	av = m.G0
	b = av - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aw-(b+720)) < 131073 {
		goto e
	}
	Fn8678(m, b+720)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(V+-1) {
		goto p
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto f
	}
g:
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto q
	}
	f = A
r:
	if f == 0 {
		g = A
		goto s
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = aA
s:
	if g == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[50])))
	if int32(uint32(r)>>16) != g {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	B = e + aB
	C = r & 65535
	D = C << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	ce = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ce
t:
	W = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	Fn9881(m, b+560, b+448, b+432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(Y+-1) {
		goto u
	}
	z = float64(0)
	ar = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_gt(ar, z)|base.F64_lt(ar, z) == 1 {
		c = e
		goto b
	}
	q = z
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2768
	return
a:
	return
v:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	E = 0
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bg == 7 {
		goto x
	}
	h = E
y:
	if h == 0 {
		i = E
		goto z
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aF
z:
	if i == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[51])))
	if int32(uint32(s)>>16) != i {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	F = c + aG
	G = s & 65535
	H = G << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	cg = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cg
A:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab == 0 {
		goto B
	}
	if ab != 7 {
		goto j
	}
	ch = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ch) != 0 {
		goto j
	}
B:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ac
C:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	ae = 4688823493624594432
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	Fn9876(m, b+576, b+352, b+336, b+320, b+304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bw
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	if 1 < uint64(y+-1) {
		goto D
	}
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto d
	}
k:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bK
	N = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto E
	}
	l = N
F:
	if l == 0 {
		n = N
		goto G
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aQ
G:
	if n == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[52])))
	if int32(uint32(u)>>16) != n {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	O = c + aR
	P = u & 65535
	Q = P << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bM
	cl = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cl
H:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	Fn9870(m, b+592, b+192, b+176, b+160)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if aU == 0 {
		goto w
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	Fn9166(m, b+576, b+144, 136600, b+128, 3451200, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	v = 0
	w = Fn10106(m, v, 2)
	a = m.M
	cm = *(*float64)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 7 {
		goto I
	}
	o = v
J:
	if o == 0 {
		p = v
		goto K
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aW
K:
	if p == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[53])))
	if int32(uint32(x)>>16) != p {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	R = c + aX
	S = x & 65535
	T = S << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b0
	cn = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cn
n:
	al = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = 4681715013512069120
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	Fn9876(m, b+512, b+96, b+80, b+64, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	U = 0
	Fn10112(m, w, U, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+w))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(w)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if a0 == U {
		goto v
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn9166(m, b+576, b+16, 146936, b, 3451344, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = float64(1)
	goto c
f:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	c = az
	goto b
p:
	if V == 0 {
		goto g
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a5
	ay = Fn10003(m, b+480)
	a = m.M
	if ay == 0 {
		goto g
	}
	goto f
q:
	f = base.I32_trunc_sat_f64_u(cd)
	goto r
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	Fn9162(m, b+576, b+464, 101520, 3450768)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto t
u:
	as = float64(0)
	if Y == 0 {
		q = as
		goto c
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	aE = Fn10003(m, b+416)
	a = m.M
	if aE == 0 {
		q = as
		goto c
	}
	c = e
	goto b
x:
	h = base.I32_trunc_sat_f64_u(cf)
	goto y
i:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	Fn9162(m, b+576, b+400, 265360, 3450840)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto A
j:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	Fn10157(m, b+640, b+384, 128032, 3450912)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	Fn10157(m, b+624, b+368, 128016, 3450984)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bp
	goto C
d:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bA
	I = 0
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto L
	}
	j = I
M:
	if j == 0 {
		k = I
		goto N
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aM
N:
	if k == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[54])))
	if int32(uint32(t)>>16) != k {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	J = c + aN
	K = t & 65535
	L = K << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	cj = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cj
O:
	af = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ag
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	Fn9870(m, b+704, b+256, b+240, b+224)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto k
D:
	if y == 0 {
		goto d
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	aL = Fn10003(m, b+288)
	a = m.M
	if aL != 0 {
		goto k
	}
	goto d
L:
	j = base.I32_trunc_sat_f64_u(ci)
	goto M
o:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	Fn9162(m, b+576, b+272, 269720, 3451056)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto O
E:
	l = base.I32_trunc_sat_f64_u(ck)
	goto F
l:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	Fn9162(m, b+576, b+208, 244376, 3451128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto H
I:
	o = base.I32_trunc_sat_f64_u(cm)
	goto J
m:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	Fn9162(m, b+576, b+112, 245008, 3451272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, b, au, av, d, e, aw, ax, ay, az, aA, u, f, aB, g, q int32
	var aC, v, w, x, aD, aE, aF, y, h, aG, i, r, aH, z, A, B int32
	var aI, aJ, aK, C, j, aL, k, s, aM, D, E, F, aN, aO, aP, G int32
	var l, aQ, n, t, aR, H, I, J, aS, aT, aU, aV, aW, aX int32
	var c, K, aY, aZ, a0, L, a1, a2, N, a3, a4, a5, a6, O, a7, a8 int64
	var P, a9, ba, Q, R, bb, bc, bd, be, S, T, bf, bg, bh, bi, U int64
	var V, bj, bk, bl, bm, W, X, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, Y, Z, bx, by, bz, bA, aa, bB, bC, bD, bE, bF, bG, bH, bI int64
	var ab, ac, ad, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, o, ae, bT int64
	var bU, bV, af, bW, bX, ag, ah int64
	var bY, ai, aj, bZ, b0, ak, al, b1, b2, b3, b4, b5, b6, am, an, b7 float64
	var b8, b9, ca, ao, ap, aq, ar, as, p float64
	at = m.G0
	b = at - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+784)) < 131073 {
		goto f
	}
	Fn8678(m, b+784)
	a = m.M
	av = m.ExcPending
	if av != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+480)))
	bY = *(*float64)(unsafe.Add(a, uint32(e)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	Fn9870(m, b+592, b+496, b+480, b+464)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(L+-1) {
		goto p
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto g
	}
h:
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ah != 1 {
		goto q
	}
	if base.F64_eq(as, float64(92)) != 0 {
		goto b
	}
c:
	p = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2832
	return
a:
	return
b:
	p = float64(1)
	goto d
g:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bZ
	if N == 0 {
		goto r
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	Fn9166(m, b+736, b+432, 304, b+416, 3381216, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	b0 = *(*float64)(unsafe.Add(a, uint32(e)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = b0
	if O != 9 {
		goto s
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	Fn8778(m, b+560, b+320)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(P+-1) {
		goto t
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+560))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto i
	}
j:
	C = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bt == 7 {
		goto u
	}
	j = C
v:
	if j == 0 {
		k = C
		goto w
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aL
w:
	if k == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[55])))
	if int32(uint32(s)>>16) != k {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	D = d + aM
	E = s & 65535
	F = E << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	b6 = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b6
x:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn8800(m, b+720, b+192, b+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
y:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bA
z:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(aa+-1) {
		goto A
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+736))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto l
	}
	goto b
p:
	if L == 0 {
		goto h
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	ax = Fn10003(m, b+448)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	Fn10157(m, b+624, b+400, 97168, 6204264)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto B
	}
	h = y
C:
	if h == 0 {
		i = y
		goto D
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aG
D:
	if i == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[56])))
	if int32(uint32(r)>>16) != i {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	z = d + aH
	A = r & 65535
	B = A << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bk
	b4 = *(*float64)(unsafe.Add(a, uint32(z+B+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b4
E:
	W = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	Fn9870(m, b+544, b+368, b+352, b+336)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	goto z
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	Fn10157(m, b+688, b+288, 97168, 3381288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = 0
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto F
	}
	f = u
G:
	if f == 0 {
		g = u
		goto H
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = aB
H:
	if g == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[57])))
	if int32(uint32(q)>>16) != g {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	v = d + aC
	w = q & 65535
	x = w << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	b2 = *(*float64)(unsafe.Add(a, uint32(v+x+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b2
I:
	S = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	Fn9870(m, b+720, b+256, b+240, b+224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto y
t:
	if P == 0 {
		goto j
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	az = Fn10003(m, b+304)
	a = m.M
	if az == 0 {
		goto j
	}
	goto i
F:
	f = base.I32_trunc_sat_f64_u(b1)
	goto G
n:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	Fn9162(m, b+544, b+272, 45304, 3381360)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto I
B:
	h = base.I32_trunc_sat_f64_u(b3)
	goto C
m:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	Fn9162(m, b+544, b+384, 45304, 6204336)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto E
u:
	j = base.I32_trunc_sat_f64_u(b5)
	goto v
k:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	Fn9162(m, b+544, b+208, 45304, 3381432)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto x
l:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
	G = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bF == 7 {
		goto J
	}
	l = G
K:
	if l == 0 {
		n = G
		goto L
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aQ
L:
	if n == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[58])))
	if int32(uint32(t)>>16) != n {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	H = d + aR
	I = t & 65535
	J = I << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	b8 = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b8
M:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b9
	if ad != 9 {
		goto N
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	Fn9604(m, b+640, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
O:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	Fn9870(m, b+656, b+96, b+80, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	ca = *(*float64)(unsafe.Add(a, uint32(e)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ca
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+736)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	bT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	Fn9870(m, b+528, b+48, b+32, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(af+-1) {
		goto P
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto e
	}
	goto b
A:
	if aa == 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	aP = Fn10003(m, b+160)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto l
J:
	l = base.I32_trunc_sat_f64_u(b7)
	goto K
o:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	Fn9162(m, b+544, b+144, 264936, 3381504)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto M
N:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	Fn10157(m, b+640, b+128, 304, 3381576)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto O
e:
	aq = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if ag != 1 {
		goto Q
	}
	if base.F64_eq(aq, float64(92)) != 0 {
		goto b
	}
	goto c
P:
	if af == 0 {
		goto e
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	aX = Fn10003(m, b)
	a = m.M
	if aX != 0 {
		goto b
	}
	goto e
Q:
	ar = float64(0)
	if base.I32_wrap_i64(ag) != 1 {
		p = ar
		goto d
	}
	if base.I32_trunc_sat_f64_u(aq) != 92 {
		p = ar
		goto d
	}
	goto b
q:
	if base.I32_wrap_i64(ah) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(as) == 92 {
		goto b
	}
	goto c
	goto c
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var ag, a, ah, ai, aj, ak, al, i, w, p, x, y, z, d, am, an int32
	var ao, A, ap, aq, ar, as, B, C, e, D, s, at, au, av, E, aw int32
	var ax, ay, az, aA, aB, aC, t, aD, F, q, aE, aF, aG, G, r, H int32
	var I, u, aH, aI, k, J, K, aJ, aK, aL, L, N, O, P, Q, aM int32
	var R, S, aN, aO, aP, aQ int32
	var j, aR, aS, aT, aU, aV, aW, f, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, T, U, bd, V, be, bf, bg, bh int64
	var bi, bj, g, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, W, X, bD, Y, bE, bF, bG, bH, bI, bJ int64
	var bK, Z, bL, bM, bN, aa, ab, bO, bP, ac, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, c, l, cq, cr, cs, n, ct, cu, h, o, cv, cw, ad, v, ae float64
	var af float64
	ag = m.G0
	a = ag - 2736
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto j
	}
	ah = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ah-(a+688)) < 131073 {
		goto j
	}
	Fn8678(m, a+688)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = j
	aR = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aS
	Fn3230(m, a+672, l1, a+512)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9120(m, a+640, 2)
	b = m.M
	aT = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aW
	Fn9551(m, a+624, a+496)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	cp = *(*float64)(unsafe.Add(b, uint32(a)+624))
	w = base.I32_trunc_sat_f64_u(cp)
	p = i + w
	x = *(*int32)(unsafe.Add(b, uint32(p)))
	if x == al {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(a)+632))
	c = float64(0)
s:
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = c
	if y != 72 {
		goto t
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	d = base.I32_trunc_sat_f64_u(c)
u:
	if 2147483646 < uint32(d) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(am) <= uint32(d) {
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(an) <= uint32(d) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(b, uint32(p)+4))
	f = *(*int64)(unsafe.Add(b, uint32(i+ao+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = f
d:
	U = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = U
	bd = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bd
	if base.I32_wrap_i64(U) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_u(w)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = V
	be = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = be
	Fn9424(m, a+576, a+384, d)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
w:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bg
e:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bi
	B = *(*int32)(unsafe.Add(b, uint32(a)+680))
	if B != 72 {
		goto x
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if bj != 1 {
		goto f
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto n
	}
	e = base.I32_trunc_sat_f64_u(l)
y:
	if 2147483646 < uint32(e) {
		goto o
	}
	if base.F64_ne(l, base.F64_convert_i32_u(e)) != 0 {
		goto o
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+672))
	D = base.I32_trunc_sat_f64_u(cq)
	s = i + D
	at = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(at) <= uint32(e) {
		goto g
	}
	au = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(au) <= uint32(e) {
		goto g
	}
	av = *(*int32)(unsafe.Add(b, uint32(s)+4))
	g = *(*int64)(unsafe.Add(b, uint32(i+av+e<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = g
h:
	X = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = X
	bD = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bD
	if base.I32_wrap_i64(X) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(D)
	Y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Y
	bE = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bE
	Fn9424(m, a+560, a+272, e)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bG
A:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bI
i:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bK
	Fn10157(m, a+560, a+256, 317016, 4498152)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Z
	bL = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bL
	if base.I32_wrap_i64(Z) != 7 {
		goto B
	}
	cr = *(*float64)(unsafe.Add(b, uint32(a)+640))
	if base.I32_trunc_sat_f64_u(cr) == 0 {
		goto b
	}
B:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bN
	aa = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ab
	bO = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bP
	Fn3232(m, a+576, l1, a+240, a+224)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ac = int64(*(*uint32)(unsafe.Add(b, uint32(a)+648)))
	aC = *(*int32)(unsafe.Add(b, uint32(a)+600))
	if aC != 1 {
		goto C
	}
	t = base.I32_wrap_i64(ac)
	if t == 72 {
		goto D
	}
	if t == 81 {
		goto E
	}
	if t != 0 {
		goto F
	}
	Fn10017(m, 42, 96824)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
G:
	Fn10017(m, 42, 96824)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aP = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aP == 0 {
		goto H
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cm
	Fn10004(m, l0, a+16, a)
	b = m.M
I:
	m.G0 = a + 2736
	return
c:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = T
	goto d
t:
	if y&-129 != 67 {
		goto J
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a4
	Fn9060(m, a+560, a+448, a+432)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a6
	goto e
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto K
	}
	z = 0
L:
	d = z
	goto u
K:
	z = -1
	goto L
m:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a0
	Fn9878(m, a+592, a+416, a+400)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
v:
	if f&4398046511104 != 0 {
		A = a + 560
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
J:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ba
	Fn9878(m, a+560, a+480, a+464)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bc
	goto e
g:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = W
	goto h
f:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bA
	Fn9878(m, a+560, a+336, a+320)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bC
	goto i
x:
	if B&-129 != 67 {
		goto f
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if bq != 1 {
		goto f
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bu
	Fn9060(m, a+560, a+368, a+352)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bw
	goto i
n:
	if base.F64_gt(l, float64(0)) != 0 {
		goto M
	}
	C = 0
N:
	e = C
	goto y
M:
	C = -1
	goto N
o:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bn
	Fn9878(m, a+560, a+304, a+288)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bp
	goto i
z:
	if g&4398046511104 != 0 {
		E = a + 560
		*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
b:
	af = base.F64_add(c, float64(1))
	if base.F64_lt(af, base.F64_convert_i32_u(x)) != 0 {
		c = af
		goto s
	}
	goto k
C:
	if ac == 0 {
		goto G
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ci
	Fn9292(m, a+560, a+208, a+192, a+176)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
F:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cc
	Fn9292(m, a+560, a+64, a+48, a+32)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if bY != 1 {
		goto O
	}
	ct = *(*float64)(unsafe.Add(b, uint32(a)+576))
	h = ct
P:
	o = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto p
	}
	r = base.I32_trunc_sat_f64_u(o)
Q:
	if base.F64_ne(o, base.F64_convert_i32_u(r)) != 0 {
		goto b
	}
	cv = *(*float64)(unsafe.Add(b, uint32(a)+640))
	H = i + base.I32_trunc_sat_f64_u(cv)
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	if I != -1 {
		Q = I
		goto R
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b4
	u = a + 144
	aH = 0
	aI = m.G0
	k = aI - 16
	m.G0 = k
	J = *(*int32)(unsafe.Add(b, _consts[0]))
	cw = *(*float64)(unsafe.Add(b, uint32(u)))
	K = J + base.I32_trunc_sat_f64_u(cw)
	aJ = *(*int32)(unsafe.Add(b, uint32(K)+4))
	aK = *(*int32)(unsafe.Add(b, uint32(K)+8))
	aL = *(*int32)(unsafe.Add(b, uint32(aJ-aK+J)))
	if aL&2147483647 == 2147483646 {
		P = aH
		goto S
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(u)+8))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(u)))
	*(*int64)(unsafe.Add(b, uint32(k))) = b6
	L = Fn9061(m, k)
	b = m.M
	N = 0
	if N < L {
		goto T
	}
	O = N
U:
	P = O
S:
	m.G0 = k + 16
	Q = P
R:
	if uint32(Q) <= uint32(r) {
		goto b
	}
	aM = *(*int32)(unsafe.Add(b, uint32(H)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
W:
	*(*uint8)(unsafe.Add(b, uint32(i+aM+r)+4)) = uint8(S)
	goto b
D:
	cs = *(*float64)(unsafe.Add(b, uint32(a)+640))
	n = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto q
	}
	q = base.I32_trunc_sat_f64_u(n)
X:
	if 2147483646 < uint32(q) {
		goto r
	}
	if base.F64_ne(n, base.F64_convert_i32_u(q)) != 0 {
		goto r
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bR
	Fn10112(m, base.I32_trunc_sat_f64_u(cs), q, a+80)
	b = m.M
	goto b
q:
	if base.F64_gt(n, float64(0)) != 0 {
		goto Y
	}
	F = 0
Z:
	q = F
	goto X
Y:
	F = -1
	goto Z
r:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bX
	Fn9292(m, a+560, a+128, a+112, a+96)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
O:
	aF = *(*int32)(unsafe.Add(b, uint32(a)+584))
	if aF != 1 {
		goto aa
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b0
ab:
	cu = *(*float64)(unsafe.Add(b, uint32(a)+560))
	h = cu
	goto P
aa:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b2
	Fn9062(m, a+560, a+160)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto ab
p:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ac
	}
	G = 0
ad:
	r = G
	goto Q
ac:
	G = -1
	goto ad
T:
	O = L
	goto U
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		R = 0
		goto ae
	}
	ad = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ad)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto af
	}
	ae = v
ag:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
ae:
	S = R
	goto W
af:
	ae = base.F64_add(v, ad)
	goto ag
H:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(l0))) = co
	goto I
}
func Fn3528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, ax, ay, G, h, i, az, j, r, aA, H, I, J, aB, aC int32
	var K, aD, L, aE, f, N, k, aF, l, s, aG, O, P, Q, aH, aI int32
	var d, g, e, R, aJ, n, t, aK, S, T, U, aL, aM, aN, aO, o int32
	var u, aP, V, W, X, aQ, aR, aS, aT, aU, p, v, aV, Y, Z, aa int32
	var aW, aX, aY, aZ, a0, q, w, a1, ab, ac, ad, a2, a3, a4, a5 int32
	var c, ae, a6, a7, a8, a9, af, ag, ba, bb, x, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, y, z, ah, ai, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, A, B, aj, ak, bv, bw, al, bx, by, bz, bA, bB, bC, bD int64
	var C, D, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, am, an, ao, ap, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var E, F, aq, ar, b4, b5, b6, b7 int64
	var b8, b9, ca, as, at, cb, cc, cd, ce, au, av, cf, cg, ch float64
	aw = m.G0
	b = aw - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+688)) < 131073 {
		goto c
	}
	Fn8678(m, b+688)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == c {
		goto o
	}
	if ae != 7 {
		goto d
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(b8) != 0 {
		goto d
	}
o:
	G = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto p
	}
	i = G
q:
	if i == 0 {
		j = G
		goto r
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = az
r:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[59])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	H = h + aA
	I = r & 65535
	J = I << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	ca = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ca
s:
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	Fn10157(m, b+640, b+432, 262944, 3161544)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bb
d:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	if 1 < uint64(x+-1) {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		f = K
		goto b
	}
	d = K
f:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto u
	}
	g = 0
v:
	e = d + g
w:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = br
	R = 0
	if g == R {
		n = R
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	n = aJ
x:
	if n == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+3161688+n<<2&28)))
	if int32(uint32(t)>>16) != n {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = d + aK
	T = t & 65535
	U = T << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	ce = *(*float64)(unsafe.Add(a, uint32(S+U+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ce
y:
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	aj = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	Fn9870(m, b+512, b+320, b+304, b+288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(al+-1) {
		goto z
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+512))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto h
	}
i:
	m.G0 = b + 2736
	return
a:
	return
p:
	i = base.I32_trunc_sat_f64_u(b9)
	goto q
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	Fn9162(m, b+544, b+448, 245536, 3161472)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto s
b:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	N = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto A
	}
	k = N
B:
	if k == 0 {
		l = N
		goto C
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	l = aF
C:
	if l == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+l<<2&28)+uint32(_consts[60])))
	if int32(uint32(s)>>16) != l {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	O = f + aG
	P = s & 65535
	Q = P << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	cc = *(*float64)(unsafe.Add(a, uint32(O+Q+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cc
D:
	y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	Fn9870(m, b+672, b+384, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = f
	goto f
t:
	if x == 0 {
		aD = *(*int32)(unsafe.Add(a, _consts[0]))
		f = aD
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = Fn10003(m, b+416)
	a = m.M
	if aE != 0 {
		d = L
		goto f
	}
	f = L
	goto b
A:
	k = base.I32_trunc_sat_f64_u(cb)
	goto B
j:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	Fn9162(m, b+544, b+400, 277784, 3161616)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto D
u:
	g = base.I32_trunc_sat_f64_u(cd)
	goto v
E:
	Fn10017(m, 42, 96824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	Fn9162(m, b+544, b+336, 264544, 3161688)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto y
h:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	if g != 0 {
		goto G
	}
	o = 0
H:
	if o == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+3161760+o<<2&28)))
	if int32(uint32(u)>>16) != o {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = d + aP
	W = u & 65535
	X = W << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	cf = *(*float64)(unsafe.Add(a, uint32(V+X+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cf
I:
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	Fn9870(m, b+608, b+240, b+224, b+208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aS == 0 {
		goto F
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	Fn9166(m, b+624, b+192, 161104, b+176, 3161832, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	if g != 0 {
		goto J
	}
	p = 0
K:
	if p == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+3161904+p<<2&28)))
	if int32(uint32(v)>>16) != p {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = d + aV
	Z = v & 65535
	aa = Z << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	cg = *(*float64)(unsafe.Add(a, uint32(Y+aa+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cg
L:
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	Fn9870(m, b+560, b+144, b+128, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aY == 0 {
		goto E
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	Fn9166(m, b+544, b+96, 111736, b+80, 3161976, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b0
	if g != 0 {
		goto M
	}
	q = 0
N:
	if q == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+3162048+q<<2&28)))
	if int32(uint32(w)>>16) != q {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = d + a1
	ac = w & 65535
	ad = ac << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b1
	ch = *(*float64)(unsafe.Add(a, uint32(ab+ad+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ch
n:
	E = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	aq = 4681849153930657792
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto w
z:
	if al == 0 {
		goto i
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	aN = Fn10003(m, b+272)
	a = m.M
	if aN == 0 {
		goto i
	}
	goto h
G:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	o = aO
	goto H
k:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	Fn9162(m, b+544, b+256, 269176, 3161760)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto I
J:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	p = aU
	goto K
l:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	Fn9162(m, b+544, b+160, 277784, 3161904)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto L
M:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	q = a0
	goto N
m:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	Fn9162(m, b+544, b+64, 245008, 3162048)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, ar, as, at, au, v, d, e, av, f, q, aw, w, x, y int32
	var ax, z, g, ay, h, r, az, A, B, C, aA, aB, aC, i, aD, aE int32
	var aF, aG, aH, aI, D, j, aJ, k, s, aK, E, F, G, aL, aM, aN int32
	var H, I, aO, aP, aQ, aR, J, l, aS, K, aT, aU, aV, L, n, o int32
	var aW, p, t, aX, N, O, P, aY, aZ int32
	var c, Q, R, a0, a1, S, a2, a3, a4, a5, a6, a7, T, U, a8, a9 int64
	var ba, bb, V, W, bc, bd, be, bf, bg, bh, X, bi, bj, bk, bl, bm int64
	var bn, Y, Z, bo, bp, bq, br, bs, bt, bu, bv, u, bw, bx, by, bz int64
	var bA, bB, bC, aa, ab, ac, bD, bE, bF, ad, ae, bG, bH, af, bI, bJ int64
	var bK, bL, bM, ag, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, ah, ai, aj, ak, b6, b7 int64
	var al, am, b8, b9, ca, cb, cc, an, ao, cd, ce, cf, cg, ch, ap, ci float64
	var cj, ck float64
	aq = m.G0
	b = aq - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+832)) < 131073 {
		goto c
	}
	Fn8678(m, b+832)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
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
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	R = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	Fn9906(m, b+640, b+544, b+528)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(S+-1) {
		goto m
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+640))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto d
	}
e:
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto n
	}
	o = L
o:
	if o == 0 {
		p = L
		goto p
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(n+o)+6)))
	p = aW
p:
	if p == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+p<<2&28)+uint32(_consts[61])))
	if int32(uint32(t)>>16) != p {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+o)+12))
	N = n + aX
	O = t & 65535
	P = O << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b3
	ck = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ck
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
q:
	m.G0 = b + 2880
	return
a:
	return
d:
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto r
	}
	e = v
s:
	if e == 0 {
		f = v
		goto t
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = av
t:
	if f == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[62])))
	if int32(uint32(q)>>16) != f {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	w = d + aw
	x = q & 65535
	y = x << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a5
	b9 = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = b9
u:
	T = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	z = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto v
	}
	g = z
w:
	if g == 0 {
		h = z
		goto x
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ay
x:
	if h == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[63])))
	if int32(uint32(r)>>16) != h {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	A = d + az
	B = r & 65535
	C = B << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	cb = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cb
y:
	V = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	Fn10157(m, b+752, b+464, 3152, 3466104)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	Fn9870(m, b+816, b+448, b+432, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = d + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = X
	cc = *(*float64)(unsafe.Add(a, uint32(i)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cc
	if X != 9 {
		goto z
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	Fn10157(m, b+768, b+320, 3152, 3466176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bn
	Fn9603(m, b+784, b+304, b+288)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
A:
	u = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	if 1 < uint64(u+-1) {
		goto B
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto j
	}
b:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	goto q
m:
	if S == 0 {
		goto e
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	au = Fn10003(m, b+512)
	a = m.M
	if au == 0 {
		goto e
	}
	goto d
r:
	e = base.I32_trunc_sat_f64_u(b8)
	goto s
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	Fn9162(m, b+608, b+496, 244248, 3465960)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto u
v:
	g = base.I32_trunc_sat_f64_u(ca)
	goto w
i:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	Fn9162(m, b+608, b+480, 245536, 3466032)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
z:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Fn10157(m, b+704, b+400, 45176, 6206280)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	Fn10157(m, b+688, b+384, 3152, 6206352)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	Fn9870(m, b+784, b+368, b+352, b+336)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto A
j:
	D = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto C
	}
	j = D
D:
	if j == 0 {
		k = D
		goto E
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aJ
E:
	if k == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[64])))
	if int32(uint32(s)>>16) != k {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	E = d + aK
	F = s & 65535
	G = F << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	ce = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ce
F:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(i)+144)))
	cf = *(*float64)(unsafe.Add(a, uint32(i)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	Fn10157(m, b+720, b+240, 236432, 3466320)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	Fn9878(m, b+608, b+224, b+208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	if base.I32_wrap_i64(af) != 195 {
		goto l
	}
	H = 1
	cg = *(*float64)(unsafe.Add(a, uint32(b)+688))
	I = d + base.I32_trunc_sat_f64_u(cg)
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if aO < H {
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	J = H
	ap = base.F64_convert_i32_u(aP)
G:
	Fn9120(m, b+656, 2)
	a = m.M
	ci = *(*float64)(unsafe.Add(a, uint32(b)+656))
	l = d + base.I32_trunc_sat_f64_u(ci)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ap
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aS)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if K != 0 {
		goto H
	}
	aT = Fn10115(m, 296064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aT)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	bN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	Fn9394(m, b+608, b+160, 2222160, b+144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
I:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	Fn9933(m, b+608, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
B:
	if u == 0 {
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	aI = Fn10003(m, b+272)
	a = m.M
	if aI == 0 {
		goto b
	}
	goto j
C:
	j = base.I32_trunc_sat_f64_u(cd)
	goto D
k:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	Fn9162(m, b+608, b+256, 245448, 3466248)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto F
l:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	Fn9869(m, b+608, b+192, b+176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+616)))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+608))
	J = aR
	ap = ch
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(K)
	goto I
n:
	o = base.I32_trunc_sat_f64_u(cj)
	goto o
f:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	Fn9162(m, b+608, b+48, 269720, 3466392)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, c, aq, ar, as, at, au, av, aw, ax, ay, s int32
	var e, az, f, k, aA, t, u, v, aB, aC, w, aD, aE, aF, aG, l int32
	var x, g, aH, h, n, aI, y, z, A, aJ, aK, B, aL, aM, aN, aO int32
	var o, C, i, aP, j, p, aQ, D, E, F, aR, aS, G, aT, aU, aV int32
	var aW, aX, aY, aZ int32
	var d, H, a0, a1, a2, a3, a4, a5, I, a6, a7, a8, a9, q, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, J int64
	var K, L, br, bs, N, O, P, Q, R, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, S, T, U, bG, bH, V, W, X, Y, Z int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, aa, ab, ac, bZ, b0, ad, ae, af, ag, ah, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ai int64
	var ca, cb, cc, r, cd, ce, cf, aj, cg, ch, ak, ci, cj, al float64
	am = m.G0
	b = am - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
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
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H == d {
		goto c
	}
	if H != 7 {
		goto j
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto c
	}
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	Fn10157(m, b+736, b+560, 268120, 3083064)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a3
	c = *(*int32)(unsafe.Add(a, _consts[0]))
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	Fn10157(m, b+2816, b+544, 261336, 3083136)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a6
	if base.I32_wrap_i64(I) != 72 {
		goto l
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ar = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cb))))
	q = 1
	r = base.F64_convert_i32_u(ar)
m:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	Fn10157(m, b+720, b+512, 268176, 3083208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = q
	if q != 1 {
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bc != 1 {
		goto d
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(r, cd) != 0 {
		goto e
	}
n:
	s = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto o
	}
	e = s
p:
	if e == 0 {
		f = s
		goto q
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = az
q:
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[66])))
	if int32(uint32(k)>>16) != f {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + aA
	u = k & 65535
	v = u << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bo
	cf = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = cf
r:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	Fn10157(m, b+2816, b+448, 267592, 3083424)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	w = base.I32_wrap_i64(L)
	if w != 72 {
		goto s
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn10157(m, b+2816, b+384, 268192, 3083496)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aj))
	N = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	Fn9083(m, b+2816, b+368, b+352, b+336)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = b + 704
t:
	bA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bB
	x = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC == 7 {
		goto u
	}
	g = x
v:
	if g == 0 {
		h = x
		goto w
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aH
w:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[67])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + aI
	z = n & 65535
	A = z << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bD
	ch = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = ch
x:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	Fn10157(m, b+2816, b+304, 97064, 3083784)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	U = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	B = base.I32_wrap_i64(U)
	if B != 72 {
		goto y
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bH
	Fn10157(m, b+2816, b+240, 268216, 3083856)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ak))
	V = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = W
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Y
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	bI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	Fn9083(m, b+2816, b+224, b+208, b+192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	o = b + 704
z:
	bT = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	C = 0
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto A
	}
	i = C
B:
	if i == 0 {
		j = C
		goto C
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aP
C:
	if j == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[68])))
	if int32(uint32(p)>>16) != j {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aQ
	E = p & 65535
	F = E << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bW
	cj = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = cj
D:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	Fn10157(m, b+2816, b+160, 97064, 3084144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	G = base.I32_wrap_i64(ac)
	if G != 72 {
		goto E
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	Fn10157(m, b+2816, b+96, 268240, 3084216)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(al))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	Fn9083(m, b+2816, b+80, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
i:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2832
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a8
	Fn9872(m, b+2816, b+528)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	q = a9
	r = cc
	goto m
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn10157(m, b+704, b+32, 214584, 3083280)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn9881(m, b+2816, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto k
d:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	au = Fn10149(m, b+496, b+480)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 1 {
		goto n
	}
	goto e
o:
	e = base.I32_trunc_sat_f64_u(ce)
	goto p
f:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	Fn9162(m, b+2816, b+464, 268136, 3083352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto r
F:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aj
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	Fn10157(m, b+688, b+432, 268192, 3083568)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if w == 0 {
		goto H
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	Fn9166(m, b+672, b+416, 352, b+400, 3083640, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	l = b + 672
	goto t
u:
	g = base.I32_trunc_sat_f64_u(cg)
	goto v
g:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	Fn9162(m, b+2816, b+320, 245368, 3083712)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ak
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn10157(m, b+2816, b+288, 268216, 3083928)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bM
	if B == 0 {
		goto G
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bQ
	Fn9166(m, b+2816, b+272, 352, b+256, 3084000, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bS
	o = b + 672
	goto z
A:
	i = base.I32_trunc_sat_f64_u(ci)
	goto B
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	Fn9162(m, b+2816, b+176, 268152, 3084072)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = al
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	Fn10157(m, b+2816, b+144, 268240, 3084288)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b5
	if G == 0 {
		goto F
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	Fn9166(m, b+2816, b+128, 352, b+112, 3084360, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ar, b, as, at, z, e, k, au, l, r, av, A, B, C, aw, ax int32
	var h, ay, az, aA, aB, aC, aD, aE, D, s, d, E, aF, aG, F, aH int32
	var aI, t, aJ, aK, aL, G, aM, i, aN, aO, aP, aQ, H, aR, aS, aT int32
	var c, aU, aV, aW, aX, I, J, aY, aZ, n, K, a0, a1, a2, L, a3 int64
	var a4, N, O, a5, a6, o, P, a7, a8, a9, Q, ba, bb, bc, bd, R int64
	var S, be, bf, bg, bh, f, bi, u, T, bj, bk, v, bl, bm, w, g int64
	var U, V, bn, bo, j, p, W, bp, bq, X, br, bs, Y, Z, bt, bu int64
	var bv, bw, aa, bx, by, bz, bA, bB, ab, bC, bD, bE, bF, bG, bH, ac int64
	var ad, bI, bJ, ae, af, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV int64
	var bW, bX, bY, ag, ah, bZ, ai, aj, b0, b1, ak, b2, x, y, b3, al float64
	var am, q, b4, an, ao, ap, aq, b5 float64
	ar = m.G0
	b = ar - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+944)) < 131073 {
		goto k
	}
	Fn8678(m, b+944)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	z = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aU == 7 {
		goto r
	}
	k = z
s:
	if k == 0 {
		l = z
		goto t
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = au
t:
	if l == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[69])))
	if int32(uint32(r)>>16) != l {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	A = e + av
	B = r & 65535
	C = B << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aV
	bX = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bX
u:
	I = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	Fn9881(m, b+928, b+560, b+544)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = e + l1
	bY = *(*float64)(unsafe.Add(a, uint32(h)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bY
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	K = int64(*(*uint8)(unsafe.Add(a, uint32(h)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	Fn9870(m, b+784, b+528, b+512, b+496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(L+-1) {
		goto v
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto m
	}
n:
	bZ = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bZ
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	Fn9870(m, b+736, b+432, b+416, b+400)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(Q+-1) {
		goto w
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto o
	}
p:
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn5184(m, b+800, l1, b+64, b+48, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bP
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto x
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2992
	return
a:
	return
r:
	k = base.I32_trunc_sat_f64_u(bW)
	goto s
l:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	Fn9162(m, b+800, b+576, 453800, 4049664)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto u
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto y
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	Fn10004(m, l0, b+464, b+448)
	a = m.M
	goto b
v:
	if L == 0 {
		goto n
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	az = Fn10003(m, b+480)
	a = m.M
	if az == 0 {
		goto n
	}
	goto m
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
o:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	Fn10157(m, b+880, b+368, 128816, 4049736)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(b)+888)))
	if S == 72 {
		goto z
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	Fn9115(m, b+864, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	Fn10116(m, b+336)
	a = m.M
z:
	D = base.I32_trunc_sat_f64_u(b0)
	s = e + D
	d = 0
d:
	if S != 72 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E <= d {
		goto e
	}
	if uint32(E) <= uint32(d) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aF) <= uint32(d) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(e+aG+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto B
	}
	v = 1
	x = base.F64_reinterpret_i64(f)
q:
	i = d + 1
	j = v
	q = x
f:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = q
	b4 = *(*float64)(unsafe.Add(a, uint32(h)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	W = int64(*(*uint8)(unsafe.Add(a, uint32(h)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	Fn9870(m, b+672, b+272, b+256, b+240)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(X+-1) {
		goto C
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4607182418800017408
	H = 1
D:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bz != 0 {
		goto E
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(b5) == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	Fn9116(m, b+800, b+144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
F:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if H == 0 {
		goto G
	}
	if ab == 0 {
		goto H
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto b
w:
	if Q == 0 {
		goto p
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	aC = Fn10003(m, b+384)
	a = m.M
	if aC == 0 {
		goto p
	}
	goto o
e:
	H = 0
	goto D
A:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	Fn9207(m, b+800, b+320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+808))
	y = *(*float64)(unsafe.Add(a, uint32(b)+800))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	t = e + base.I32_trunc_sat_f64_u(b3)
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aJ) < 3 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aK) <= 2 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aL)+16))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
j:
	V = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(V+-1) {
		goto J
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+688))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto e
	}
	i = d
	j = w
	q = y
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(D)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	Fn9424(m, b+800, b+288, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	v = bk
	x = b2
	goto q
B:
	if f&4398046511104 == 0 {
		goto K
	}
	F = b + 800
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+808))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	u = bi
	ak = b1
L:
	if base.I32_wrap_i64(u) != 0 {
		v = u
		x = ak
		goto q
	}
	goto c
K:
	u = int64(uint64(f)>>43) & 255
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto L
i:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = U
	goto j
I:
	if g&4398046511104 != 0 {
		G = b + 688
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
J:
	if V == 0 {
		i = d
		j = w
		q = y
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	aM = Fn10003(m, b+304)
	a = m.M
	if aM != 0 {
		goto e
	}
	i = d
	j = w
	q = y
	goto f
g:
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn5184(m, b+640, l1, b+208, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(aa+-1) {
		goto M
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		d = i
		goto d
	}
	goto h
C:
	if X == 0 {
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	aO = Fn10003(m, b+224)
	a = m.M
	if aO != 0 {
		goto h
	}
	goto g
M:
	if aa == 0 {
		d = i
		goto d
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	aQ = Fn10003(m, b+160)
	a = m.M
	if aQ == 0 {
		d = i
		goto d
	}
	goto h
G:
	if ab == 0 {
		goto N
	}
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto b
H:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
x:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
}
func Fn5327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, aB, b, I, w, g, J, aC, aD, x, c, j, aE, k, y, aF int32
	var K, L, N, aG, aH, aI, aJ, O, l, aK, n, z, aL, P, Q, R int32
	var aM, h, aN, aO, S, o, aP, p, A, aQ, T, U, V, aR, aS, aT int32
	var aU, W, X, aV, aW, Y, B, C, i, Z, aX, aY, aa, aZ, ab, a0 int32
	var ac, ad, d, f, ae, a1, a2, a3, a4, af, ag, q, a5, r, D, a6 int32
	var ah, ai, aj, a7, a8, a9, ba, ak, s, bb, t, E, bc, al, am, an int32
	var bd, be, bf, bg, bh, bi, bj, ao, ap, F, aq, ar, bk, G, bl, bm int32
	var bn, bo int32
	var e, bp, bq, br, bs, H, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, as, bG, at, au, bH, bI, bJ, bK, bL, bM, bN, bO, av int64
	var bP, aw, ax, bQ, bR, bS, bT, u, bU, bV, bW, bX, ay, az, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aA int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB float64
	_, _, _ = aW, aX, a3
	v = 0
	aB = m.G0
	b = aB - 2688
	m.G0 = b
	I = -1
	w = v
	g = v
	J = v
m:
	if I == 1 {
		d = w
		f = g
		ae = J
		goto c
	}
	if 33030144 <= uint32(b+624) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+624)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = g
	Fn8678(m, b+624)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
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
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto n
	}
	j = x
o:
	if j == 0 {
		k = x
		goto p
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aE
p:
	if k == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[70])))
	if int32(uint32(y)>>16) != k {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aF
	L = y & 65535
	N = L << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bq
	cs = *(*float64)(unsafe.Add(a, uint32(K+N+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = cs
q:
	H = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bt = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bt
	if H == 0 {
		goto r
	}
	if H != 7 {
		goto f
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(ct) != 0 {
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = g
	Fn10017(m, 42, 96968)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if bo != 2 {
		goto t
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
u:
	m.G0 = b + 2688
	return
a:
	bj = int32(m.ExcTag)
	co = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bj == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
c:
	if ae != 0 {
		goto x
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn9881(m, b+392, b+128, b+112)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 2
	a2 = *(*int32)(unsafe.Add(a, _consts[19]))
	af = a2
y:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = af + -1
	cy = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto z
	}
	q = ag
A:
	if q == 0 {
		r = ag
		goto B
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = a5
B:
	if r == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[71])))
	if int32(uint32(D)>>16) != r {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	ah = d + a6
	ai = D & 65535
	aj = ai << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	cz = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = cz
C:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b3
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
n:
	j = base.I32_trunc_sat_f64_u(cr)
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = g
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	Fn9162(m, b+504, b+272, 245536, 3619032)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = g
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	Fn10157(m, b+576, b+256, 263464, 3619104)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	Fn10157(m, b+544, b+240, 124552, 3619176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	O = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC == 7 {
		goto E
	}
	l = O
F:
	if l == 0 {
		n = O
		goto G
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aK
G:
	if n == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[72])))
	if int32(uint32(z)>>16) != n {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + aL
	Q = z & 65535
	R = Q << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	cv = *(*float64)(unsafe.Add(a, uint32(P+R+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = cv
H:
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	bG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bG
	h = b + 616
	if base.I32_wrap_i64(as) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	l = base.I32_trunc_sat_f64_u(cu)
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = g
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	Fn9162(m, b+488, b+224, 245536, 3619248)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto H
I:
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	Fn9166(m, b+472, b+208, 263464, b+192, 3619320, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	S = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto J
	}
	o = S
K:
	if o == 0 {
		p = S
		goto L
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aP
L:
	if p == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[73])))
	if int32(uint32(A)>>16) != p {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	T = c + aQ
	U = A & 65535
	V = U << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	cx = *(*float64)(unsafe.Add(a, uint32(T+V+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = cx
M:
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	bP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	if base.I32_wrap_i64(av) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
J:
	o = base.I32_trunc_sat_f64_u(cw)
	goto K
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	Fn9162(m, b+440, b+176, 245536, 3619392)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto M
N:
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn9166(m, b+424, b+160, 124552, b+144, 3619464, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	X = W + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = X
	bS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	if W < aV {
		ab = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	aW = 0
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	if Y <= B {
		Z = B
		goto O
	}
	C = B
P:
	if C != 0 {
		goto Q
	}
	i = 8
R:
	if i < Y {
		C = i
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = i
	Z = i
O:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = Fn8674(m, aY, Z*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = aa
	if aa != 0 {
		goto S
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = a0 + ab*164 + -164
	ad = b + 292
	if ad == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	d = c
	f = h
	ae = 0
	goto c
S:
	aZ = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = aZ
	goto j
Q:
	i = C << 1
	goto R
T:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 1
	af = a4
	goto y
z:
	q = base.I32_trunc_sat_f64_u(cy)
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = f
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	Fn9162(m, b+344, b+96, 245536, 3619536)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	Fn9166(m, b+328, b+80, 263464, b+64, 3619608, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b9
	ak = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 7 {
		goto U
	}
	s = ak
V:
	if s == 0 {
		t = ak
		goto W
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = bb
W:
	if t == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[74])))
	if int32(uint32(E)>>16) != t {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	al = d + bc
	am = E & 65535
	an = am << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	cB = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = cB
X:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cf
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if be != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
U:
	s = base.I32_trunc_sat_f64_u(cA)
	goto V
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = f
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	Fn9162(m, b+312, b+48, 245536, 3619680)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	cg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	Fn9166(m, b+296, b+32, 124552, b+16, 3619752, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	bh = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if bh != 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = f
	cm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	Fn10015(m, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
v:
	ao = int32(co)
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	F = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = b + 292
	ar = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ar == 0 {
		goto l
	}
	if aq == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if bk == aq {
		goto Z
	}
	G = 0
aa:
	if G != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(b)+2684))
		bm = *(*int32)(unsafe.Add(a, uint32(b)+2680))
		I = G
		w = bl
		g = bm
		J = ap
		goto m
	}
	Fn66(m, F, ap)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	G = ar
	goto aa
t:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto u
}
func Fn5385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ak, a, al, am, d, i, j, l, n, an, ao, ap, o, aq, ar, p int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, q, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM int32
	var c, r, s, e, t, u, aN, aO, aP, aQ, aR, v, f, w, aS, aT int64
	var aU, aV, k, x, y, z, A, aW, aX, aY, aZ, g, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, B, a8, a9, C, D, E, F, ba, bb, bc, bd, G int64
	var H, I, J, be, bf, bg, bh, h, bi, bj, bk, bl, bm, bn, K, L int64
	var N, O, P, Q, bo, bp, R, bq, br, S, bs, bt, bu, bv, T, bw int64
	var bx, U, V, W, X, Y, Z, by, bz, aa, ab, ac, ad, bA, bB, bC int64
	var bD, bE, bF, ae, bG, bH, af, bI, bJ int64
	var bK, bL, bM, ag, ah, bN, ai, aj float64
	ak = m.G0
	a = ak - 3168
	m.G0 = a
	if 33030144 <= uint32(a+1120) {
		goto e
	}
	al = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(al-(a+1120)) < 131073 {
		goto e
	}
	Fn8678(m, a+1120)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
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
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	i = Fn10114(m, l1, 1)
	b = m.M
	j = d + i
	bK = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = bK
	r = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto l
	}
	Fn10056(m, i)
	b = m.M
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 37
	l = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_convert_i32_u(l)
	n = d + l
	s = int64(*(*uint8)(unsafe.Add(b, uint32(n)+128)))
	bL = *(*float64)(unsafe.Add(b, uint32(n)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = bL
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	t = 4691803582452727808
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aR
	Fn9933(m, a+928, a+736, a+720, a+704, a+688, a+672)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = 4691778018807382016
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = v
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = f
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f
	Fn9329(m, a+1104, a+656, a+640)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aV
	Fn9888(m, a+1088, a+624, a+608)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if k == 0 {
		goto f
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	o = base.I32_trunc_sat_f64_u(bM)
	if k != 7 {
		goto m
	}
	if o == 0 {
		goto f
	}
m:
	aq = *(*int32)(unsafe.Add(b, _consts[75]))
	ar = Fn10113(m, aq+3838, i)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(ar)
	p = base.I32_wrap_i64(k)
	if p == 81 {
		goto n
	}
	if p != 72 {
		goto o
	}
	as = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	if as == 0 {
		goto p
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	Fn10157(m, a+1024, a+448, 97256, 4230384)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = z
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aZ
	Fn9870(m, l0, a+432, a+416, a+400)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
q:
	a4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a5
g:
	q = *(*int32)(unsafe.Add(b, uint32(a)+1064))
	if q == 81 {
		goto r
	}
	if q != 72 {
		goto s
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aD = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(bN))+12))
	if aD == 0 {
		goto t
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	Fn10157(m, a+1008, a+144, 97264, 4230528)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	N = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bp
	Fn9870(m, a+1040, a+128, a+112, a+96)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
u:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bt
h:
	m.G0 = a + 3168
	return
a:
	return
i:
	bm = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bn
	goto g
b:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = h
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = h
	Fn9106(m, l0, a+496, a+480, a+464)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
f:
	Fn10017(m, 42, 97192)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = G
	Fn10157(m, a+992, a+336, 97256, 6239688)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = I
	be = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bh
	Fn9870(m, a+1056, a+320, a+304, a+288)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
n:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a7
	Fn8778(m, a+864, a+592)
	b = m.M
	B = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if 1 < uint64(B+-1) {
		goto v
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+864))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto j
	}
	goto b
p:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = g
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	Fn8733(m, l0, a+384, a+368, a+352)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto q
j:
	C = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = C
	Fn10157(m, a+1024, a+560, 97256, 4230456)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = E
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bd
	Fn9870(m, l0, a+544, a+528, a+512)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
v:
	if B == 0 {
		goto b
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a9
	aw = Fn10003(m, a+576)
	b = m.M
	if aw == 0 {
		goto b
	}
	goto j
k:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bJ
	goto h
c:
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ae
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bH
	af = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ae
	Fn9179(m, a+1040, a+176, a+160)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
s:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aa
	Fn10157(m, a+976, a+48, 97264, 6239760)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ac = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ad
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	bA = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bD
	Fn9870(m, a+928, a+32, a+16, a)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bF
	goto h
r:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bv
	Fn8778(m, a+800, a+272)
	b = m.M
	T = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if 1 < uint64(T+-1) {
		goto w
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+800))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto d
	}
	goto c
t:
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = R
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = br
	S = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	Fn9192(m, a+1040, a+80, a+64)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto u
d:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = U
	Fn10157(m, a+1008, a+240, 97264, 4230600)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Y
	by = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bz
	Fn9870(m, a+1040, a+224, a+208, a+192)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
w:
	if T == 0 {
		goto c
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bx
	aH = Fn10003(m, a+256)
	b = m.M
	if aH == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn5477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aH, b, aI, aJ, aK, H, c, d, aL, p, x, aM, I, J, K, aN int32
	var aO, aP, q, y, aQ, L, N, O, aR, aS, aT, r, z, aU, P, Q int32
	var R, aV, aW, S, j, aX, s, A, aY, T, U, V, W, aZ, a0, a1 int32
	var t, B, a2, X, Y, Z, aa, a3, a4, a5, ab, a6, k, u, a7, e int32
	var ac, a8, a9, ba, bb, bc, bd, be, bf, v, C, bg, ad, ae, af, ag int32
	var bh, bi, bj, bk int32
	var f, ah, bl, bm, ai, aj, D, g, ak, bn, bo, bp, bq, al, br, bs int64
	var bt, bu, w, bv, bw, bx, by, bz, am, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, an, bK, bL, bM, bN, bO, bP, ao, ap, bQ, bR, aq, bS int64
	var bT, bU, bV, bW, bX, bY, ar, bZ, b0, b1, b2, b3, b4, b5, b6, as int64
	var at, au, b7, E, av, aw, ax, ay, b8, F, az, aA, b9, ca, cb, h int64
	var cc, cd, ce, cf, cg, ch int64
	var aB, aC, ci, i, cj, ck, cl, G, aD, aE, cm, cn, aF, aG, l, n float64
	var co, o float64
	aH = m.G0
	b = aH - 2640
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aI-(b+544)) < 131073 {
		goto g
	}
	Fn8678(m, b+544)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ah+-1) {
		goto w
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 453024)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(ai) != 0 {
		D = ai
		goto x
	}
	Fn9120(m, b+2624, 2)
	a = m.M
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l5))) = ci
	D = aj
x:
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(g) == 0 {
		goto y
	}
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = i
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if g == 7 {
		goto z
	}
	d = H
A:
	if d == 0 {
		p = H
		goto B
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = aL
B:
	if p == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[76])))
	if int32(uint32(x)>>16) != p {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	I = c + aM
	J = x & 65535
	K = J << 3
	*(*int64)(unsafe.Add(a, uint32(I+K+x&65528)+8)) = 0
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))) = uint8(aN)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = i
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = al
	if d != 0 {
		goto D
	}
	q = 0
E:
	if q == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[77])))
	if int32(uint32(y)>>16) != q {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	L = c + aQ
	N = y & 65535
	O = N << 3
	*(*int64)(unsafe.Add(a, uint32(L+O+y&65528)+8)) = 0
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))) = uint8(aR)
F:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = w
	if d != 0 {
		goto G
	}
	r = 0
H:
	if r == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[78])))
	if int32(uint32(z)>>16) != r {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	P = c + aU
	Q = z & 65535
	R = Q << 3
	*(*int64)(unsafe.Add(a, uint32(P+R+z&65528)+8)) = 0
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))) = uint8(aV)
I:
	S = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l3)))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bz == 7 {
		goto J
	}
	j = S
K:
	if j == 0 {
		s = S
		goto L
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	s = aX
L:
	if s == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[79])))
	if int32(uint32(A)>>16) != s {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + aY
	U = A & 65535
	V = 3
	W = U << (uint(V) % 32)
	ck = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(T+W+A&65528)+8)) = ck
	*(*uint8)(unsafe.Add(a, uint32(T+U+W&524224))) = uint8(am)
	if uint32(base.I32_wrap_i64(am)) < uint32(V) {
		goto n
	}
	Fn10056(m, j)
	a = m.M
n:
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	Fn5476(m, b+528, b+272, b+256, b+240)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = i
	if d != 0 {
		goto M
	}
	t = 0
N:
	if t == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[80])))
	if int32(uint32(B)>>16) != t {
		goto o
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	X = c + a2
	Y = B & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	cl = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(X+aa+B&65528)+8)) = cl
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < uint32(Z) {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	Fn10157(m, b+528, b+192, 452960, 4032384)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ao+-1) {
		goto O
	}
	G = float64(0)
	aD = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(aD, G)|base.F64_lt(aD, G) == 1 {
		goto q
	}
	h = 7
	o = G
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = o
	if d != 0 {
		goto P
	}
	v = 0
Q:
	if v == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[81])))
	if int32(uint32(C)>>16) != v {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ad = c + bg
	ae = C & 65535
	af = 3
	ag = ae << (uint(af) % 32)
	*(*float64)(unsafe.Add(a, uint32(ad+ag+C&65528)+8)) = o
	*(*uint8)(unsafe.Add(a, uint32(ad+ae+ag&524224))) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < uint32(af) {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	m.G0 = b + 2640
	return
w:
	if ah == 0 {
		goto i
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	aK = Fn10003(m, b+416)
	a = m.M
	if aK == 0 {
		goto i
	}
	goto h
d:
	Fn10017(m, 42, 243456)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	d = base.I32_trunc_sat_f64_u(i)
	goto A
j:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	Fn9166(m, b+2624, b+400, 453000, b+384, 4032024, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto C
D:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	q = aP
	goto E
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	Fn9166(m, b+2624, b+368, 453008, b+352, 4032096, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto F
G:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = aT
	goto H
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	Fn9166(m, b+2624, b+336, 440760, b+320, 4032168, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto I
J:
	j = base.I32_trunc_sat_f64_u(cj)
	goto K
m:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	Fn9166(m, b+2624, b+304, 453000, b+288, 4032240, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto n
M:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = a1
	goto N
o:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	Fn9166(m, b+2624, b+224, 453008, b+208, 4032312, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto p
q:
	ab = c + l1
	cm = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cm
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	bS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	Fn10157(m, b+496, b+160, 6328, 4032456)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	k = b + 448
	u = b + 144
	a7 = m.G0
	e = a7 - 48
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ac == 6 {
		goto R
	}
	if ac != 33 {
		goto S
	}
	bV = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bW
	Fn8721(m, e+32, e+16)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bY
	Fn8779(m, k, e)
	a = m.M
s:
	m.G0 = e + 48
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(ar+-1) {
		goto T
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto t
	}
	goto d
O:
	aE = float64(0)
	ap = 7
	if ao == 0 {
		h = ap
		o = aE
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	a5 = Fn10003(m, b+176)
	a = m.M
	if a5 == 0 {
		h = ap
		o = aE
		goto b
	}
	goto q
R:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*float64)(unsafe.Add(a, uint32(u)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+base.I32_trunc_sat_f64_u(cn))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[82]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(ba)>>4) & 1)
	goto s
S:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto s
t:
	Fn9120(m, b+480, 4)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	Fn10157(m, b+464, b+112, 376, 4032528)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	Fn9306(m, b+2624, b+96, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	as = D + -1
	if 3 < uint64(as) {
		goto e
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto U
	}
	at = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(at) {
		goto V
	}
	au = at
W:
	E = au
u:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto f
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto X
	}
	ax = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ax) {
		goto Y
	}
	ay = ax
Z:
	F = ay
v:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	Fn9895(m, b+2624, b+64, b+48, b+32, 2, b+432)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	co = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	h = cb
	o = co
	goto b
T:
	if ar == 0 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	bb = Fn10003(m, b+128)
	a = m.M
	if bb == 0 {
		goto d
	}
	goto t
e:
	E = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
U:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
aa:
	b7 = Fn9997(m, l)
	a = m.M
	E = b7
	goto u
V:
	au = 9221120237041090560
	goto W
f:
	F = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto v
X:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto f
	}
ab:
	b8 = Fn9997(m, n)
	a = m.M
	F = b8
	goto v
Y:
	ay = 9221120237041090560
	goto Z
P:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = bf
	goto Q
r:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	Fn9166(m, b+2624, b+16, 440760, b, 4032600, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, i, n, au, j, o, av, d, x, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, y, r, f, z, aF, aG, A, aH, s, aI, aJ int32
	var aK, B, aL, aM, k, p, aN, e, C, aO, aP, aQ, aR, D, aS, aT int32
	var aU, aV, aW, aX, q, aY, aZ, a0, t, a1, a2, a3, a4, a5 int32
	var c, a6, a7, a8, a9, ba, bb, bc, bd, be, E, bf, bg, bh, bi, bj int64
	var bk, bl, bm, F, G, H, I, bn, u, J, K, bo, bp, bq, br, L int64
	var N, bs, O, bt, bu, P, Q, g, bv, bw, bx, by, h, R, S, bz int64
	var bA, bB, bC, bD, bE, bF, T, bG, bH, bI, bJ, bK, U, bL, bM, bN int64
	var bO, bP, bQ, V, W, bR, bS, X, Y, bT, bU, Z, aa, bV, bW, bX int64
	var bY, ab, ac, ad, bZ, ae, b0, v, w, af, ag, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, ah, ai, aj, ak, cb, cc int64
	var cd, ce, al, am, l, cf, cg, an, ao, ch, ci, cj, ap, aq float64
	ar = m.G0
	b = ar - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+800)) < 131073 {
		goto j
	}
	Fn8678(m, b+800)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	n = i + l1
	cd = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cd
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	Fn10157(m, b+736, b+544, 316048, 5272224)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	j = b + 640
	o = b + 528
	av = m.G0
	d = av - 48
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if x == 6 {
		goto q
	}
	if x != 33 {
		goto r
	}
	bb = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bc
	Fn8721(m, d+32, d+16)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	Fn8779(m, j, d)
	a = m.M
k:
	m.G0 = d + 48
	E = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(E+-1) {
		goto s
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+640))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243456)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = *(*float64)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(ce))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[82]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(ay)>>4) & 1)
	goto k
r:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto k
l:
	Fn9120(m, b+720, 4)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	Fn10157(m, b+704, b+496, 376, 5272296)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	Fn9306(m, b+624, b+480, b+464)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+736))
	F = *(*int64)(unsafe.Add(a, uint32(b)+744))
	G = F + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	H = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(H) {
		goto u
	}
	I = H
v:
	u = I
n:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	Fn9895(m, b+784, b+448, b+432, b+416, 1, b+616)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	Fn10157(m, b+768, b+400, 135176, 5272368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
	O = N & 4294967295
	if O == 72 {
		goto w
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	Fn9115(m, b+624, b+384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Fn10116(m, b+368)
	a = m.M
w:
	cf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	y = base.I32_trunc_sat_f64_u(cf)
	r = i + y
	f = 0
x:
	if O != 72 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if z <= f {
		goto c
	}
	if uint32(z) <= uint32(f) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aF) <= uint32(f) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+aG+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bZ
	if base.I32_wrap_i64(ad) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = base.F64_convert_i32_u(y)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	Fn9424(m, b+688, b+128, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
A:
	q = f + 1
f:
	v = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn10157(m, b+624, b+112, 139696, 5272440)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	aZ = Fn10129(m, b+96, 102208, 10)
	a = m.M
	if aZ != 0 {
		t = b + 704
		goto B
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	Fn10157(m, b+656, b+80, 594416, 5272512)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	t = b + 656
B:
	b3 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	Fn10157(m, b+624, b+64, 694200, 5272584)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn10157(m, b+624, b+48, 183536, 5272656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn10157(m, b+624, b+32, 593888, 5272728)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ak
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9887(m, b+624, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = q
	goto x
s:
	if E == 0 {
		goto m
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	az = Fn10003(m, b+512)
	a = m.M
	if az == 0 {
		goto m
	}
	goto l
b:
	u = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto n
t:
	if base.F64_ge(l, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	bn = Fn9997(m, l)
	a = m.M
	u = bn
	goto n
u:
	I = 9221120237041090560
	goto v
d:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	goto e
c:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bB != 0 {
		goto D
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(ch) == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bD
	Fn9116(m, b+624, b+320)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
E:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bF
	T = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))))
	ci = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	k = b + 568
	p = b + 304
	aN = m.G0
	e = aN - 48
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if C == 6 {
		goto F
	}
	if C != 33 {
		goto G
	}
	bH = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bI
	Fn8721(m, e+32, e+16)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bK
	Fn8779(m, k, e)
	a = m.M
o:
	m.G0 = e + 48
	U = *(*int64)(unsafe.Add(a, uint32(b)+576))
	if 1 < uint64(U+-1) {
		goto H
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+568))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto g
	}
p:
	Fn10017(m, 42, 243456)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	Fn9207(m, b+624, b+352)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	cg = *(*float64)(unsafe.Add(a, uint32(b)+736))
	s = i + base.I32_trunc_sat_f64_u(cg)
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aI) < 3 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aJ) <= 2 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = *(*int64)(unsafe.Add(a, uint32(i+aK)+16))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
i:
	S = *(*int64)(unsafe.Add(a, uint32(b)+592))
	if 1 < uint64(S+-1) {
		goto J
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+584))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		q = f
		goto f
	}
	goto c
z:
	if g&4398046511104 != 0 {
		A = b + 624
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
h:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	goto i
I:
	if h&4398046511104 != 0 {
		B = b + 584
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
J:
	if S == 0 {
		q = f
		goto f
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	aL = Fn10003(m, b+336)
	a = m.M
	if aL == 0 {
		q = f
		goto f
	}
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(cj))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[82]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(aQ)>>4) & 1)
	goto o
G:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto o
g:
	D = b + 624
	Fn9120(m, D, 4)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	Fn10157(m, D, b+272, 376, 5272800)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = W
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	Fn9306(m, b+624, b+256, b+240)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = -2251799813685248
	X = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn9895(m, b+624, b+224, b+208, b+192, 0, b+560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	Fn5620(m, b+624, b+176, b+160, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2848
	return
H:
	if U == 0 {
		goto p
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	aR = Fn10003(m, b+288)
	a = m.M
	if aR == 0 {
		goto p
	}
	goto g
	goto g
}
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, c, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, h, am, an, ao, i, ap, aq, e, ar, s, as, j, at, au int32
	var f, av, t, aw, ax, ay, az, aA, k, aB, aC, l, aD, aE, aF, n int32
	var aG, aH, aI int32
	var d, u, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV int64
	var aW, w, aX, aY, x, y, z, g, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, A, B, bd, be, o, C, D, bf, bg, bh int64
	var p, E, F, bi, bj, bk, bl, bm, G, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, H, I, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var J, K, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, L, N int64
	var bS, O, bT, bU, q, P, Q, r, R, S, bV, T, bW, bX, U, bY float64
	var bZ, V, b0, b1 float64
	W = m.G0
	b = W - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+768)) < 131073 {
		goto i
	}
	Fn8678(m, b+768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Z + l1
	bS = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bS
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	aa = Fn10129(m, b+592, 446248, 1)
	a = m.M
	if aa != 0 {
		goto s
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	ab = Fn10129(m, b+512, 136408, 1)
	a = m.M
	if ab != 0 {
		goto t
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	ac = Fn10129(m, b+384, 226024, 1)
	a = m.M
	if ac != 0 {
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	ad = Fn10129(m, b+256, 97272, 1)
	a = m.M
	if ad != 0 {
		goto j
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	ae = Fn10129(m, b+240, 125960, 1)
	a = m.M
	if ae != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 4693142306579021824
	aS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	v = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = v
	if aS&4294967167 != v {
		goto v
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	af = Fn10130(m, b+192, b+176)
	a = m.M
	if af != 0 {
		goto k
	}
v:
	w = 67
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	aX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	x = 4693142375298498560
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	ag = Fn10154(m, b+160, b+144)
	a = m.M
	if ag != 0 {
		goto k
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	ah = Fn10154(m, b+112, b+96)
	a = m.M
	if ah == 0 {
		goto l
	}
	Fn5927(m, b+736, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	Fn5930(m, b+608, l1, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	Fn10015(m, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2832
	return
c:
	V = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = V
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(n)
	Fn5927(m, b+704, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if n&127 != 67 {
		goto w
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bI&4294967167 != 67 {
		goto d
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bM
	Fn10122(m, b+2816, b+416, b+400)
	a = m.M
x:
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = b1
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto m
	}
	Fn10056(m, l1)
	a = m.M
m:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
n:
	U = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = U
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(l)
	Fn5927(m, b+704, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l&127 != 67 {
		goto y
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if by&4294967167 != 67 {
		goto e
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bC
	Fn10122(m, b+2816, b+320, b+304)
	a = m.M
z:
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = bZ
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto o
	}
	Fn10056(m, l1)
	a = m.M
o:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto b
l:
	T = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = T
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(k)
	Fn5927(m, b+720, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if k&127 != 67 {
		goto A
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bo&4294967167 != 67 {
		goto f
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn10122(m, b+704, b+16, b)
	a = m.M
p:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = bX
	H = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto B
	}
	Fn10056(m, l1)
	a = m.M
B:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto b
k:
	bV = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bV
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	Fn5940(m, b+2816, b, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto l
j:
	Fn5927(m, b+736, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	Fn5930(m, b+624, l1, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	Fn10015(m, b+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	r = *(*float64)(unsafe.Add(a, uint32(c)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto C
	}
	R = float64(0)
	if base.F64_gt(r, R)|base.F64_lt(r, R) != 1 {
		goto g
	}
	goto n
t:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	q = *(*float64)(unsafe.Add(a, uint32(c)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto D
	}
	P = float64(0)
	if base.F64_gt(q, P)|base.F64_lt(q, P) == 1 {
		goto q
	}
	goto c
s:
	Fn5927(m, b+2816, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = O
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(h)
	Fn5933(m, b+704, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if h&127 != 67 {
		goto E
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if a3&4294967167 != 67 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a7
	Fn10122(m, b+2816, b+544, b+528)
	a = m.M
F:
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = bU
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto r
	}
	Fn10056(m, l1)
	a = m.M
r:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto b
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	Fn9559(m, b+2816, b+576, b+560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto F
E:
	if h != 1 {
		goto h
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if a8 != 1 {
		goto h
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+704))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(O, bT)
	goto r
q:
	Fn5927(m, b+2816, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)+424))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	if o&127 != 67 {
		goto G
	}
	e = -32
H:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	if ar != base.I32_trunc_sat_f64_u(Q) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))) = 0
I:
	s = e + 4
	if s != 0 {
		e = s
		goto H
	}
G:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	C = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	Fn5928(m, l0, l1, b+480, b+464)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
D:
	if i&255 == 0 {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = be
	ap = Fn10003(m, b+496)
	a = m.M
	if ap == 0 {
		goto c
	}
	goto q
g:
	Fn5927(m, b+2816, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)+424))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	if p&127 != 67 {
		goto J
	}
	f = -32
K:
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	if av != base.I32_trunc_sat_f64_u(S) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = 0
L:
	t = f + 4
	if t != 0 {
		f = t
		goto K
	}
J:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	E = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn5928(m, l0, l1, b+288, b+272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
C:
	if j&255 == 0 {
		goto g
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	at = Fn10003(m, b+368)
	a = m.M
	if at != 0 {
		goto n
	}
	goto g
f:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	Fn9559(m, b+704, b+48, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto p
A:
	if k != 1 {
		goto f
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bt != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	bW = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(T, bW)
	goto p
e:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	Fn9559(m, b+2816, b+352, b+336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto z
y:
	if l != 1 {
		goto e
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bD != 1 {
		goto e
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(U, bY)
	goto o
d:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	Fn9559(m, b+2816, b+448, b+432)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto x
w:
	if n != 1 {
		goto d
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bN != 1 {
		goto d
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(V, b0)
	goto m
}
func Fn8560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, ai, aj, ak, c, v, al, am, an, ao, ap, aq, ar, d, as int32
	var e, k, at, w, x, y, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, z, f, aM, g, l, aN, A, B int32
	var C, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var h, D, aW, aX, aY, E, F, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, n int64
	var o, G, H, bn, bo, bp, bq, br, bs, bt, bu, I, J, K, L, bv int64
	var bw, bx, by, bz, bA, bB, bC, N, O, P, Q, i, p, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, R, S, T, U, j, q, bN, bO, bP int64
	var bQ, bR, bS, V, W, bT, bU, X, Y, bV, bW, bX, bY, Z, aa, bZ int64
	var b0, b1, b2, b3, b4, ab, ac, ad, ae, b5, b6, b7, b8, af, ag, b9 int64
	var ca int64
	var cb, cc, cd, r, s, t, u, ce, cf float64
	ah = m.G0
	b = ah - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+992)) < 131073 {
		goto b
	}
	Fn8678(m, b+992)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	ak = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = c + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	cb = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aW
	Fn10157(m, b+944, b+704, 376, 2970384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aY
	Fn8763(m, b+880, b+688)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	F = 4687674091656708096
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	Fn9218(m, b+928, b+672, b+656, b+640)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	Fn9876(m, l0, b+624, b+608, b+592, b+576)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	Fn10157(m, b+976, b+560, 129200, 2970456)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = be
	Fn10157(m, b+960, b+544, 97528, 2970528)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bg
	ar = Fn10129(m, b+528, 102504, 6)
	a = m.M
	if ar == 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bi
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto j
	}
	d = 0
k:
	if d == 0 {
		e = ak
		goto l
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = as
l:
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[89])))
	if int32(uint32(k)>>16) != e {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	w = c + at
	x = k & 65535
	y = x << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	cd = *(*float64)(unsafe.Add(a, uint32(w+y+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
m:
	n = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	G = 4681743051058577408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	Fn9876(m, b+848, b+496, b+480, b+464, b+448)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	Fn10157(m, b+848, b+432, 124488, 2970672)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	Fn9878(m, b+912, b+416, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if ay == 0 {
		goto n
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	Fn9166(m, b+896, b+384, 46288, b+368, 2970744, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	Fn10157(m, b+848, b+352, 124488, 2970816)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	Fn9878(m, b+848, b+336, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if i == 0 {
		goto o
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if i != 7 {
		p = i
		s = r
		goto d
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		p = i
		s = r
		goto d
	}
o:
	p = 7
	s = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = s
	aC = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if aC == 0 {
		goto p
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	Fn9166(m, b+848, b+304, 149184, b+288, 2970888, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	Fn10157(m, b+848, b+272, 124488, 2970960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = S
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	Fn9878(m, b+848, b+256, b+240)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if j == 0 {
		goto q
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if j != 7 {
		q = j
		u = t
		goto e
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		q = j
		u = t
		goto e
	}
q:
	q = 7
	u = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = u
	aG = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if aG == 0 {
		goto r
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	Fn9166(m, b+848, b+224, 146384, b+208, 2971032, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bS
	V = 4683291163430486016
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	Fn8736(m, b+848, b+192, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Fn8736(m, b+848, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	m.G0 = b + 3040
	return
a:
	return
s:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	Fn10157(m, b+848, b+128, 97528, 2971104)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aL = Fn10129(m, b+112, 102520, 22)
	a = m.M
	if aL == 0 {
		goto t
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b0
	z = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto u
	}
	f = z
v:
	if f == 0 {
		g = z
		goto w
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aM
w:
	if g == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[90])))
	if int32(uint32(l)>>16) != g {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + aN
	B = l & 65535
	C = B << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b2
	cf = *(*float64)(unsafe.Add(a, uint32(A+C+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cf
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ac
	ad = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	Fn9876(m, b+848, b+80, b+64, b+48, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
j:
	d = base.I32_trunc_sat_f64_u(cc)
	goto k
c:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	Fn9162(m, b+848, b+512, 244464, 2970600)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == 0 {
		goto s
	}
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	Fn9166(m, b+848, b+16, 128088, b, 2971248, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto f
u:
	f = base.I32_trunc_sat_f64_u(ce)
	goto v
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	Fn9162(m, b+848, b+96, 244464, 2971176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, ae, af, r, ag, bI, bJ, bK, bL, bM, bN, D, ah, ai, bO, bP int64
	var aj, ak, bQ, bR, bS, bT, al, bU, bV, am, an, s, bW, bX, bY, bZ int64
	var ao, b0, b1, b2, b3, ap, aq, ar, b4, b5, b6, as, at, au, av, b7 int64
	var aw, ax, ay, b8, az, aA, b9, ca, cb, cc, cd, ce, aB, aC, cf, cg int64
	var ch, ci, aD int64
	var cj, b, E, aE, c, ck, cl, cm, cn, co, F, cp, cq, aF, d, cr int32
	var cs, aG, ct, cu, cv, cw, cx, cy, cz, cA, G, aH, H, aI, aJ, t int32
	var cB, aK, aL, I, J, cC, aM, K, aN, aO, e, j, aP, u, aQ, cD int32
	var aR, k, L, cE, aS, cF, aT, aU, cG, aV, v, cH, N, O, w, aW int32
	var aX, cI, x, P, y, cJ, aY, l, aZ, a0, cK, a1, a2, cL, a3, Q int32
	var cM, cN, a4, R, a5, a6, n, a7, cO, cP, S, T, U, cQ, a8, cR int32
	var o, cS, a9, ba, bb, bc, f, cT, V, W, cU, bd, g, X, be, bf int32
	var z, A, Y, cV, bg, B, Z, h, cW, cX, cY, cZ, c0, p, bh, C int32
	var aa, c1, bi, bj, bk, bl, c2, ab, bm, bn, bo, bp, bq, br, bs, c3 int32
	var bt, bu, bv, ac, c4, bw, bx, c5, by, bz, c6, bA, bB, bC, c7, c8 int32
	var c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, bD, bE, bF, bG, dk, bH, dl, q, i, dm float64
	ad = 0
	cj = m.G0
	b = cj - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = base.I32_wrap_i64(ae)
	if E&-129 == 67 {
		goto e
	}
	if E < 6 {
		goto e
	}
	af = ae & 4294967295
	de = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = base.I32_trunc_sat_f64_u(de)
	if base.B2i32(af == 7)&base.B2i32(aE == 0) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*float64)(unsafe.Add(a, uint32(l3)))
	ck = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(df))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(ck)
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	cl = Fn10151(m, b+464, b+448)
	a = m.M
	switch cl {
	case 0, 2:
		goto t
	default:
	}
	Fn10017(m, 42, 64872)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 64968)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 704
	return
b:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	Fn9135(m, b+688, b+256)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(dm, float64(0)) != 0 {
		goto u
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	aC = 4679138857768189952
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	cf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	Fn9136(m, b+688, b+240, b+224, b+208, 14)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto c
f:
	Fn10017(m, 42, 58360)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 64928)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 64816)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cn = Fn9339(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if af != 7 {
		goto w
	}
	if cn == aE {
		goto v
	}
w:
	if E != 33 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4679138857768189952
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F&-129 == 67 {
		goto f
	}
	if F < 6 {
		goto f
	}
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dg) == 0) != 0 {
		goto f
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	Fn9305(m, b+608, b+192, b+176)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if cq != 0 {
		goto k
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(dh) != 0 {
		goto k
	}
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = 4
	Fn9120(m, b+640, aF)
	a = m.M
	dj = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d = c + base.I32_trunc_sat_f64_u(dj)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bN)
	cr = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cr)
	cs = 514
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cs)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = di
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = D
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if aG != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = -536561674351640
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = -536561674351584
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = -536561674351552
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = -536561674351536
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = 9013865043984388
	ah = 4701761309509681152
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	bO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	Fn9394(m, b+688, b+80, 2098616, b+64)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
z:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	ak = 4679138857768189952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	Fn8945(m, b+576, b+48, b+32, b+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(al+-1) {
		goto A
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto g
	}
	goto c
a:
	return
x:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	Fn9295(m, b+688, b+432)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	dk = *(*float64)(unsafe.Add(a, uint32(b)+688))
	G = base.I32_trunc_sat_f64_u(dk)
	bH = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bH
	aH = 64800
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	aI = H + aH
	if H < 4 {
		I = 374761393
		J = aH
		goto B
	}
	aJ = 374761393
	t = 64804
C:
	cB = *(*int32)(unsafe.Add(a, uint32(c+t)))
	aK = base.I32_rotl(cB*-1028477379+aJ, int32(17)) * 668265263
	aL = t + 4
	if aL <= aI {
		aJ = aK
		t = aL
		goto C
	}
	I = aK
	J = t + 0
B:
	if J == aI {
		K = I
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+J)+4))
	aM = -1
	K = base.I32_rotl(cC&int32(int64(aM<<(uint(H<<3)%32))^int64(aM))*-1028477379+I, int32(17)) * 668265263
D:
	if G == 0 {
		goto b
	}
	aN = (int32(uint32(K)>>15) ^ K) * -2048144777
	aO = (int32(uint32(aN)>>13) ^ aN) * -1028477379
	e = int32(uint32(aO)>>16) ^ aO
	j = c + G
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	switch aP {
	case 0:
		goto E
	case 1:
		goto b
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[99]))
	ba = aP * 24
	bb = a9 + ba
	bc = c + bb
	f = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+6)))
	if 11 < uint32(f) {
		goto F
	}
	if f == 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	V = 0
	W = c + cT + 8
G:
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	if cU == e {
		goto H
	}
	bd = V + 1
	if f != bd {
		V = bd
		W = W + 12
		goto G
	}
	goto b
k:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	an = 4679138857768189952
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn9046(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(ao+-1) {
		goto I
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto h
	}
	goto c
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aG)
	goto z
g:
	Fn10017(m, 42, 64968)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if al == 0 {
		goto g
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	cv = Fn10003(m, b)
	a = m.M
	if cv != 0 {
		goto c
	}
	goto g
h:
	Fn10017(m, 42, 87072)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if ao == 0 {
		goto h
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	cy = Fn10003(m, b+96)
	a = m.M
	if cy != 0 {
		goto c
	}
	goto h
i:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	aA = 4679138857768189952
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	Fn9292(m, b+688, b+304, b+288, b+272)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
l:
	if bC == 0 {
		goto b
	}
	goto i
m:
	if base.F64_lt(i, float64(0)) != 0 {
		goto J
	}
	bA = 2147483647
K:
	if base.F64_ne(i, i) != 0 {
		goto L
	}
	bB = bA
M:
	bC = bB
	goto l
E:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bH
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aQ&8 != 0 {
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = cD * 20
	if aR < 1 {
		goto b
	}
	k = u
O:
	L = c + k
	cE = *(*int32)(unsafe.Add(a, uint32(L)))
	if cE != e {
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aS == 64800 {
		o = k
		goto d
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(L+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(aS)
	aq = 4679138857768189952
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	cF = Fn10130(m, b+368, b+352)
	a = m.M
	if cF != 0 {
		o = k
		goto d
	}
P:
	aT = k + 20
	if aT < aR+u {
		k = aT
		goto O
	}
	goto b
d:
	if o == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-cS), float64(20)), float64(1))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto m
	}
	bC = base.I32_trunc_sat_f64_s(i)
	goto l
N:
	if aQ&32 == 0 {
		goto Q
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	aU = b + 688
	cG = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*float64)(unsafe.Add(a, uint32(b+416)))
	v = aV + base.I32_trunc_sat_f64_u(dl)
	cH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	N = aV + cH
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+19)))
	w = O & 31
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = int32(1) << (uint(O) % 32)
	if aX < 16 {
		x = cG
		goto n
	}
	if 15 < uint32(w) {
		goto R
	}
	q = base.F64_convert_i32_u(int32(5) << (uint(w) % 32))
S:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto o
	}
	x = base.I32_trunc_sat_f64_s(q)
n:
	P = int32(int64(N) + int64(int32(20)<<(uint(O)%32)))
	if x == 0 {
		goto T
	}
	base.MemoryFill(m, P, int32(0), x)
T:
	if aW < 1 {
		goto U
	}
	y = 0
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(N+y*20)))
	aY = cJ
W:
	l = aY & int32(int64(int32(2)<<(uint(w)%32))+int64(int32(-1)))
	if aX < 32769 {
		goto X
	}
	aZ = 2
	a0 = P + int32(uint32(l)>>(uint(aZ)%32))*20 + l<<(uint(aZ)%32)&12
	cK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cK != 0 {
		goto p
	}
	a1 = y + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	Q = a1
Y:
	if Q != aW {
		y = Q
		goto V
	}
U:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = as
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = as
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	cN = cM & 223
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(cN)
Q:
	a4 = c + u
	R = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+19)))
	a5 = int32(int64(a4) + int64(int32(20)<<(uint(R)%32)))
	a6 = e
Z:
	n = a6 & int32(int64(int32(2)<<(uint(R)%32))+int64(int32(-1)))
	if int32(1)<<(uint(R)%32) < 32769 {
		goto aa
	}
	a7 = 2
	cO = *(*int32)(unsafe.Add(a, uint32(a5+int32(uint32(n)>>(uint(a7)%32))*20+n<<(uint(a7)%32)&12)))
	S = cO
ab:
	if S == 0 {
		goto b
	}
	T = u + -20 + S*20
	U = c + T
	cQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if cQ != e {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if a8 == 64800 {
		o = T
		goto d
	}
	at = int64(*(*uint8)(unsafe.Add(a, uint32(U)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(a8)
	au = 4679138857768189952
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b7
	cR = Fn10130(m, b+400, b+384)
	a = m.M
	if cR != 0 {
		o = T
		goto d
	}
ac:
	a6 = n + 1
	goto Z
o:
	cI = Fn10005(m, q)
	a = m.M
	x = cI
	goto n
R:
	q = base.F64_convert_i32_s(int32(10) << (uint(w) % 32))
	goto S
ad:
	a3 = y + 1
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(a3)
	Q = a3
	goto Y
p:
	aY = l + 1
	goto W
X:
	a2 = P + l>>3*20 + l<<1&14
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if cL == 0 {
		goto ad
	}
	goto p
aa:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(a5+n>>3*20+n<<1&14))))
	S = cP
	goto ab
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(c+bx+ba)+8))
	by = c + c5 + bw*12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz == 64800 {
		goto i
	}
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(by+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bz)
	ax = 4679138857768189952
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	c6 = Fn10130(m, b+336, b+320)
	a = m.M
	if c6 == 0 {
		goto b
	}
	goto i
H:
	bw = V + 1
	bx = a9
	goto q
F:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	X = g + bb
	be = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+8))
	z = 32
ae:
	A = z << 1
	if z < f<<1 {
		z = A
		goto ae
	}
	Y = z + -1
	if be != 0 {
		bm = be
		goto af
	}
	if uint32(A) < 8193 {
		goto ag
	}
	cV = Fn10019(m, A, 0)
	a = m.M
	p = cV
j:
	bh = 2147483647
	if uint32(p) < uint32(bh) {
		goto ah
	}
	C = bh
ai:
	if f < 1 {
		goto aj
	}
	aa = 0
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(g+bf+8+aa*12)))
	bi = c1
al:
	bj = bi & Y
	bk = 1
	bl = g + C + bj<<(uint(bk)%32)
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if c2 != 0 {
		bi = bj + bk
		goto al
	}
	ab = aa + 1
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(ab)
	if ab < f {
		aa = ab
		goto ak
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	bm = C
af:
	bn = g + bm
	bo = e & Y
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bn+bo<<1))))
	if bp == 0 {
		goto r
	}
	bq = bp
	br = bo
am:
	bs = bq & 65535
	c3 = *(*int32)(unsafe.Add(a, uint32(g+bf+-4+bs*12)))
	if c3 == e {
		goto an
	}
	bt = 1
	bu = (br + bt) & Y
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bn+bu<<(uint(bt)%32)))))
	if bv == 0 {
		goto r
	}
	bq = bv
	br = bu
	goto am
s:
	if ac == 0 {
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[99]))
	bw = ac
	bx = c4
	goto q
ag:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>3))+uint32(_consts[100]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[14]))))
	Z = bg * 12
	h = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15])))
	cW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	if uint32(cW) <= uint32(h) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15]))) = h + B
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[17]))
	cZ = 254
	*(*uint8)(unsafe.Add(a, uint32(cY+int32(uint32(h)>>4)))) = uint8(cZ)
	if B == cX {
		p = h
		goto j
	}
	base.MemoryFill(m, g+h, int32(0), B)
	p = h
	goto j
ao:
	c0 = Fn10019(m, B, 0)
	a = m.M
	p = c0
	goto j
ah:
	C = p
	goto ai
r:
	ac = 0
	goto s
an:
	ac = bs
	goto s
J:
	bA = -2147483648
	goto K
L:
	bB = 0
	goto M
}
