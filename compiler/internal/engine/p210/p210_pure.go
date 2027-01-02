package p210

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p209"
	"unsafe"
)

func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, b, a0, a1, I, c, d, a2, e, y, a3, J, K, L, a4, a5 int32
	var N, f, a6, g, z, a7, O, P, Q, a8, a9, R, h, ba, i, A int32
	var bb, S, T, U, bc, bd, be, V, j, bf, k, B, bg, W, X, Y int32
	var bh, bi, Z, l, bj, n, C, bk, aa, ab, ac, bl, bm, ad, o, bn int32
	var p, D, bo, ae, af, ag, bp, bq, ah, q, br, r, E, bs, ai, aj int32
	var ak, bt, bu, al, s, bv, t, F, bw, am, an, ao, bx, by, bz, ap int32
	var u, bA, v, G, bB, aq, ar, as, bC, bD, at, w, bE, x, H, bF int32
	var au, av, aw, bG, bH, bI int32
	var ax, bJ, bK, bL, bM, bN, bO, ay, az, aA, aB, bP, bQ, bR, bS, bT int64
	var bU, aC, aD, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, aE, aF, ch, ci, cj, ck, cl int64
	var cm, cn, co, aG, aH, aI, aJ, cp, cq, cr, cs, ct, cu, aK, aL, cv int64
	var cw, cx, cy, cz, cA, cB, cC, aM, aN, aO, aP, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, aQ, aR, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, aS, aT, aU, aV, cX, cY, cZ, c0, c1, c2, aW, aX, c3, c4, c5 int64
	var c6, aY int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm float64
	var dn, do, dp, dq float64
	aZ = m.G0
	b = aZ - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a0-(b+736)) < 131073 {
		goto b
	}
	Fn8678(m, b+736)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto m
	}
	d = I
n:
	if d == 0 {
		e = I
		goto o
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = a2
o:
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(y)>>16) != e {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	J = c + a3
	K = y & 65535
	L = K << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	c8 = *(*float64)(unsafe.Add(a, uint32(J+L+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c8
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = az
	aA = 4683236187849097216
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	Fn9870(m, b+672, b+576, b+560, b+544)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = 0
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR == 7 {
		goto q
	}
	f = N
r:
	if f == 0 {
		g = N
		goto s
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = a6
s:
	if g == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(z)>>16) != g {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	O = c + a7
	P = z & 65535
	Q = P << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bS
	da = *(*float64)(unsafe.Add(a, uint32(O+Q+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = da
t:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	Fn9881(m, b+672, b+512, b+496)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bY
	R = 0
	db = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 7 {
		goto u
	}
	h = R
v:
	if h == 0 {
		i = R
		goto w
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ba
w:
	if i == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[4])))
	if int32(uint32(A)>>16) != i {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	S = c + bb
	T = A & 65535
	U = T << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b0
	dc = *(*float64)(unsafe.Add(a, uint32(S+U+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dc
x:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	Fn10157(m, b+688, b+464, 127048, 3818760)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b9
	Fn9870(m, b+672, b+448, b+432, b+416)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	V = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto y
	}
	j = V
z:
	if j == 0 {
		k = V
		goto A
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bf
A:
	if k == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[5])))
	if int32(uint32(B)>>16) != k {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	W = c + bg
	X = B & 65535
	Y = X << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ce
	de = *(*float64)(unsafe.Add(a, uint32(W+Y+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = de
B:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	Fn9881(m, b+672, b+384, b+368)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	Z = 0
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cl == 7 {
		goto C
	}
	l = Z
D:
	if l == 0 {
		n = Z
		goto E
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bj
E:
	if n == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[6])))
	if int32(uint32(C)>>16) != n {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aa = c + bk
	ab = C & 65535
	ac = ab << 3
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cm
	dg = *(*float64)(unsafe.Add(a, uint32(aa+ac+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dg
F:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aH
	aI = 4683243884430491648
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	Fn9870(m, b+672, b+336, b+320, b+304)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ad = 0
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto G
	}
	o = ad
H:
	if o == 0 {
		p = ad
		goto I
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bn
I:
	if p == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[7])))
	if int32(uint32(D)>>16) != p {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ae = c + bo
	af = D & 65535
	ag = af << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cs
	di = *(*float64)(unsafe.Add(a, uint32(ae+ag+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = di
J:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	Fn9881(m, b+672, b+272, b+256)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	ah = 0
	dj = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz == 7 {
		goto K
	}
	q = ah
L:
	if q == 0 {
		r = ah
		goto M
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = br
M:
	if r == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[8])))
	if int32(uint32(E)>>16) != r {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ai = c + bs
	aj = E & 65535
	ak = aj << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cA
	dk = *(*float64)(unsafe.Add(a, uint32(ai+ak+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dk
N:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aN
	aO = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cD
	Fn9870(m, b+672, b+224, b+208, b+192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	al = 0
	dl = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto O
	}
	s = al
P:
	if s == 0 {
		t = al
		goto Q
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bv
Q:
	if t == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[9])))
	if int32(uint32(F)>>16) != t {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	am = c + bw
	an = F & 65535
	ao = an << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cG
	dm = *(*float64)(unsafe.Add(a, uint32(am+ao+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dm
R:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	Fn10157(m, b+672, b+160, 97168, 3819192)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	cN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	Fn9870(m, b+672, b+144, b+128, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cS
	ap = 0
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto S
	}
	u = ap
T:
	if u == 0 {
		v = ap
		goto U
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bA
U:
	if v == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[10])))
	if int32(uint32(G)>>16) != v {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aq = c + bB
	ar = G & 65535
	as = ar << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cU
	do = *(*float64)(unsafe.Add(a, uint32(aq+as+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = do
V:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	aU = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	Fn9870(m, b+672, b+80, b+64, b+48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	at = 0
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 7 {
		goto W
	}
	w = at
X:
	if w == 0 {
		x = at
		goto Y
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bE
Y:
	if x == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[11])))
	if int32(uint32(H)>>16) != x {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	au = c + bF
	av = H & 65535
	aw = av << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c0
	dq = *(*float64)(unsafe.Add(a, uint32(au+aw+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dq
Z:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	Fn9881(m, b+672, b+16, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bI == 0 {
		goto aa
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
ab:
	m.G0 = b + 2784
	return
a:
	return
m:
	d = base.I32_trunc_sat_f64_u(c7)
	goto n
c:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bO
	Fn9162(m, b+672, b+592, 444072, 3818544)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
q:
	f = base.I32_trunc_sat_f64_u(c9)
	goto r
d:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	Fn9162(m, b+672, b+528, 444040, 3818616)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto t
u:
	h = base.I32_trunc_sat_f64_u(db)
	goto v
e:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	Fn9162(m, b+672, b+480, 443768, 3818688)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto x
y:
	j = base.I32_trunc_sat_f64_u(dd)
	goto z
f:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	Fn9162(m, b+672, b+400, 444040, 3818832)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto B
C:
	l = base.I32_trunc_sat_f64_u(df)
	goto D
g:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	Fn9162(m, b+672, b+352, 444072, 3818904)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto F
G:
	o = base.I32_trunc_sat_f64_u(dh)
	goto H
h:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	Fn9162(m, b+672, b+288, 444040, 3818976)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto J
K:
	q = base.I32_trunc_sat_f64_u(dj)
	goto L
i:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	Fn9162(m, b+672, b+240, 444056, 3819048)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto N
O:
	s = base.I32_trunc_sat_f64_u(dl)
	goto P
j:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	Fn9162(m, b+672, b+176, 443768, 3819120)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto R
S:
	u = base.I32_trunc_sat_f64_u(dn)
	goto T
k:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	Fn9162(m, b+672, b+96, 444056, 3819264)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto V
W:
	w = base.I32_trunc_sat_f64_u(dp)
	goto X
l:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	Fn9162(m, b+672, b+32, 268064, 3819336)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto Z
aa:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto ab
}
func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, b, Y, Z, aa, f, e, ab, g, d, ac, p, h, ad, q, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, r, s, aH, t int32
	var u, aI, v, w, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var c, aT, aU, x, aV, aW, aX, y, z, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, A, a6, a7, a8, a9, ba, B, bb, bc, bd, be, bf, C, bg, bh int64
	var bi, bj, bk, D, bl, bm, bn, bo, bp, E, bq, br, bs, bt, bu, F int64
	var bv, bw, bx, by, bz, G, bA, bB, bC, bD, bE, H, bF, bG, bH, bI int64
	var bJ, I, bK, bL, bM, bN, bO, J, bP, bQ, bR, bS, bT, K, bU, bV int64
	var bW, L, bX, bY, bZ, N, i, b0, O, j, b1, P, Q, k, b2, R int64
	var S, b3, b4, l, b5, b6, b7, n, b8, b9, ca, T, cb, cc, U, cd int64
	var ce, V, cf, cg, W, o int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu float64
	_ = aa
	X = m.G0
	b = X - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+1024)) < 131073 {
		goto b
	}
	Fn8678(m, b+1024)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	c = 0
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
	aa = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	e = Fn10114(m, l1, 10)
	a = m.M
	ab = Fn10113(m, f+3143, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + g
	ac = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(ab)
	Fn10056(m, e)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aU
	p = 2
	Fn9120(m, b+992, p)
	a = m.M
	ch = *(*float64)(unsafe.Add(a, uint32(b)+992))
	h = g + base.I32_trunc_sat_f64_u(ch)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ad)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if q != 0 {
		goto d
	}
	ae = Fn10115(m, 445576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(ae)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	aV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	Fn9394(m, b+752, b+672, 2262480, b+656)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	Fn9304(m, b+752, b+640, b+624, b+608)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn10113(m, f+3144, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == 0 {
		goto f
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	Fn9166(m, b+1008, b+592, 99776, b+576, 3888024, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn10113(m, f+3147, e)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ak)
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	Fn9166(m, b+752, b+560, 99848, b+544, 3889176, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ba
	am = Fn10113(m, f+3140, 0)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(am)
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	Fn9166(m, b+752, b+528, 101552, b+512, 3889392, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bf
	ao = Fn10113(m, f+3146, e)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ao)
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	Fn9166(m, b+752, b+496, 99912, b+480, 3891840, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bk
	aq = Fn10113(m, f+3142, 0)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aq)
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	Fn9166(m, b+752, b+464, 101648, b+448, 3892344, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bp
	as = Fn10113(m, f+3141, e)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(as)
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	Fn9166(m, b+752, b+432, 101704, b+416, 3894072, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bu
	au = Fn10113(m, f+3149, 0)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(au)
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	Fn9166(m, b+752, b+400, 104456, b+384, 3894576, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bz
	aw = Fn10113(m, f+3148, e)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aw)
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	Fn9166(m, b+752, b+368, 100008, b+352, 3897672, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bE
	ay = Fn10113(m, f+3139, 0)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ay)
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	Fn9166(m, b+752, b+336, 104536, b+320, 3897888, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bJ
	aA = Fn10113(m, f+3151, 0)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aA)
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	Fn9166(m, b+752, b+304, 101960, b+288, 3899112, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bO
	aC = Fn10113(m, f+3150, 0)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aC)
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	Fn9166(m, b+752, b+272, 104624, b+256, 3899616, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bT
	aE = Fn10113(m, f+3138, e)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aE)
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn9166(m, b+752, b+240, 104712, b+224, 3900768, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	ci = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ci
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9166(m, b+752, b+208, 446024, b+192, 3900840, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(r)
	s = g + r
	N = int64(*(*uint8)(unsafe.Add(a, uint32(s)+576)))
	cj = *(*float64)(unsafe.Add(a, uint32(s)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cj
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	Fn9881(m, b+784, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(t)
	u = g + t
	O = int64(*(*uint8)(unsafe.Add(a, uint32(u)+2000)))
	ck = *(*float64)(unsafe.Add(a, uint32(u)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = O
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	Fn9881(m, b+752, b+144, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+752))
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = cl
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(v)
	w = g + v
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2080)))
	cm = *(*float64)(unsafe.Add(a, uint32(w)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Q
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	Fn9881(m, b+752, b+112, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+752))
	R = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cn
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if S == 0 {
		goto c
	}
	if S != 7 {
		goto i
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(co) == 0 {
		goto c
	}
i:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	Fn10157(m, b+752, b+80, 99080, 3900912)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b5
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cp
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	Fn10157(m, b+752, b+64, 101520, 3900984)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b8
	cq = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = cq
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn10157(m, b+752, b+48, 101616, 3901056)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+752))
	T = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = cr
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	Fn10157(m, b+752, b+32, 104504, 3901128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+752))
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = cs
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	Fn10157(m, b+752, b+16, 104592, 3901200)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+752))
	V = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = ct
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	Fn10157(m, b+752, b, 107328, 3901272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+752))
	W = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = cu
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	aQ = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aQ)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	m.G0 = b + 3072
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, ax, ay, d, p, f, g, az, q, aA, aB, aC, aD, c, aE int32
	var r, aF, s, t, aG, aH, u, aI, v, w, aJ, aK, aL, aM, aN, aO int32
	var aP, e, x, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var h, y, bi, bj, bk, z, A, bl, bm, bn, bo, B, bp, i, bq, br int64
	var bs, bt, C, j, bu, D, E, k, bv, F, l, bw, G, H, n, bx int64
	var I, J, by, bz, K, bA, bB, o, bC, bD, bE, L, bF, bG, N, bH int64
	var bI, O, P, bJ, Q, R, S, T, bK, bL, U, V, W, bM, bN, bO int64
	var X, Y, Z, bP, bQ, bR, aa, ab, ac, bS, bT, bU, ad, ae, af, bV int64
	var bW, bX, ag, ah, ai, bY, bZ, b0, aj, ak, al, b1, b2, b3, am, an int64
	var ao, b4, b5, b6, ap, aq, ar, b7, b8, b9, as, at, au, ca, cb, cc int64
	var cd, ce, cf, cg, av int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu float64
	aw = m.G0
	b = aw - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+1344)) < 131073 {
		goto b
	}
	Fn8678(m, b+1344)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h
	d = Fn10114(m, l1, 8)
	a = m.M
	p = 2
	Fn9120(m, b+1312, p)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	g = f + base.I32_trunc_sat_f64_u(ch)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(az)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if q != 0 {
		goto d
	}
	aA = Fn10115(m, 470288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aA)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bk
	Fn9394(m, b+1328, b+832, 2288616, b+816)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = z
	A = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = A
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bo
	Fn9304(m, b+1328, b+800, b+784, b+768)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = B
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bp
	if base.I32_wrap_i64(B) == 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	Fn9166(m, b+1232, b+752, 6328, b+736, 4248096, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bt
	c = f + d
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f + aE
	C = int64(*(*uint8)(unsafe.Add(a, uint32(r)+2688)))
	ci = *(*float64)(unsafe.Add(a, uint32(r)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = C
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bu
	Fn9881(m, b+1232, b+720, b+704)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	D = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cj
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(s)
	t = f + s
	E = int64(*(*uint8)(unsafe.Add(a, uint32(t)+576)))
	ck = *(*float64)(unsafe.Add(a, uint32(t)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ck
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	Fn9881(m, b+1296, b+688, b+672)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	u = f + aH
	F = int64(*(*uint8)(unsafe.Add(a, uint32(u)+2704)))
	cl = *(*float64)(unsafe.Add(a, uint32(u)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = F
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bw
	Fn9881(m, b+1232, b+656, b+640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	G = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = cm
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(v)
	w = f + v
	H = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2720)))
	cn = *(*float64)(unsafe.Add(a, uint32(w)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = H
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
	Fn9881(m, b+1232, b+624, b+608)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	I = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = co
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if J == 0 {
		goto c
	}
	if J != 7 {
		goto j
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		goto c
	}
j:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bz
	Fn10157(m, b+1328, b+592, 183536, 4248168)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = cq
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	Fn10157(m, b+1232, b+576, 184000, 4248240)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bC
	cr = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = cr
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	Fn10157(m, b+1232, b+560, 186552, 4248312)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cs
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	Fn10157(m, b+1232, b+544, 188448, 4248384)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	N = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ct
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	Fn10157(m, b+1232, b+528, 104480, 4248456)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	O = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cu
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	aP = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	x = e + 3879
	aQ = Fn10113(m, x, aP)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(aQ)
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	Fn10157(m, b+1232, b+512, 376, 4249320)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
	S = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	Fn9136(m, b+1232, b+496, b+480, b+464, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn10113(m, e+3881, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aT)
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = U
	V = 4691828871220166656
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = V
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	Fn9430(m, b+1232, b+448, b+432, b+416)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn10113(m, e+3882, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aV)
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	Y = 4691829146098073600
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Y
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	Fn9430(m, b+1232, b+400, b+384, b+368)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn10113(m, e+3883, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aX)
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	ab = 4691829833292840960
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ab
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bU
	Fn9430(m, b+1232, b+352, b+336, b+320)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn10113(m, e+3884, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aZ)
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ad
	ae = 4691830108170747904
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ae
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	Fn9430(m, b+1232, b+304, b+288, b+272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn10113(m, e+3885, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a1)
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ag
	ah = 4691828458903306240
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ah
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	Fn9430(m, b+1232, b+256, b+240, b+224)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn10113(m, e+3886, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(a3)
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aj
	ak = 4691829420975980544
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ak
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	Fn9430(m, b+1232, b+208, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn10113(m, e+3887, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(a5)
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = am
	an = 4691836842679468032
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = an
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b6
	Fn9430(m, b+1232, b+160, b+144, b+128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn10113(m, e+3888, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(a7)
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	aq = 4691837804752142336
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aq
	ar = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	Fn9430(m, b+1232, b+112, b+96, b+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn10113(m, e+3892, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(a9)
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	at = 4691837254996328448
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = at
	au = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cc
	Fn9430(m, b+1232, b+64, b+48, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bb == 6 {
		goto p
	}
	bc = Fn10113(m, x, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bc)
p:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd == 0 {
		goto q
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	Fn9166(m, b+1232, b+16, 6328, b, 4260480, 1)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
		*(*int64)(unsafe.Add(a, uint32(l0))) = av
		m.G0 = b + 3392
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(q)
	goto e
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var y, a, z, A, j, k, B, f, C, D, E, F, G, H, d, I int32
	var J, K, L, N, O int32
	var e, l, n, P, Q, R, S, o, T, U, V, g, p, h, W, X int64
	var Y, Z, q, aa, ab, ac, ad, ae, r, c, af, s, t, u, ag, ah int64
	var ai, aj, i, v, ak, al, am, an, ao, ap int64
	var aq, ar, w, x, as, at, au, av float64
	y = m.G0
	a = y - 2672
	m.G0 = a
	if 33030144 <= uint32(a+624) {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+624)) < 131073 {
		goto b
	}
	Fn8678(m, a+624)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = e
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	k = j + l1
	B = *(*int32)(unsafe.Add(b, uint32(k)))
	f = j + B
	aq = *(*float64)(unsafe.Add(b, uint32(f)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = aq
	l = int64(*(*uint8)(unsafe.Add(b, uint32(f)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = l
	ar = *(*float64)(unsafe.Add(b, uint32(f)+1544))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = ar
	n = int64(*(*uint8)(unsafe.Add(b, uint32(f)+1552)))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	P = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	S = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Q
	Fn9876(m, a+576, a+320, a+304, a+288, a+272)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[15]))
	if D != 0 {
		w = float64(87784)
		goto d
	}
	E = Fn9337(m)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	w = base.F64_convert_i32_u(E)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = w
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = o
	T = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = o
	V = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	Fn9164(m, a+544, a+256, a+240)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(k)))
	d = j + H
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	x = *(*float64)(unsafe.Add(b, uint32(d)+248))
	as = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if base.F64_ne(as, float64(0)) != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = g
	p = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1552)))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	at = *(*float64)(unsafe.Add(b, uint32(d)+1544))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = at
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	W = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	Z = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Z
	Fn9876(m, a+544, a+224, a+208, a+192, a+176)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = q
	aa = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aa
	if q&4294967167 != 67 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ac
c:
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	af = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = af
	au = *(*float64)(unsafe.Add(b, uint32(a)+544))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4694392451299803136
	Fn10143(m, a+560, 3, a+400)
	b = m.M
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	u = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	ag = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ah
	Fn9118(m, a+384, a+144, a+128, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	Fn10015(m, a+80)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = i
	av = *(*float64)(unsafe.Add(b, uint32(d)+1544))
	v = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1552)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = av
	ak = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	an = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = v
	Fn9876(m, a+480, a+64, a+48, a+32, a+16)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a))) = ap
	Fn10015(m, a)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ae
	Fn9072(m, a+544, a+160)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, aK, aL, I, c, e, aM, f, t, aN, J, K, L, aO, aP int32
	var N, g, aQ, h, u, aR, O, P, Q, aS, aT, aU, R, i, aV, j int32
	var v, aW, S, T, U, aX, aY, aZ, V, k, a0, l, w, a1, W, X int32
	var Y, a2, a3, a4, a5, x, y, n, a6, o, z, a7, Z, aa, ab, a8 int32
	var a9, ac, ba, bb, bc, bd, be, ad, p, bf, q, A, bg, ae, af, ag int32
	var bh, bi, bj, bk, bl, ah, r, bm, s, B, bn, ai, aj, ak, bo, bp int32
	var bq, br, bs int32
	var d, bt, bu, bv, bw, al, am, bx, by, bz, bA, bB, bC, an, ao, ap int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, C, D, aq, ar, bL, bM, as, bN int64
	var bO, bP, bQ, bR, bS, at, au, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, E, F, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, av, cl, cm, aw, ax, ay, cn, co, cp, cq, cr int64
	var cs, ct, cu, az, aA, cv, cw, cx, cy, cz, cA, cB, cC, aB, aC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, G, H, aD, aE, cL, cM, cN, cO, cP int64
	var cQ int64
	var cR, cS, cT, cU, aF, aG, cV, cW, aH, aI, cX, cY, cZ, c0, c1, c2 float64
	var c3, c4 float64
	aJ = m.G0
	b = aJ - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-(b+912)) < 131073 {
		goto d
	}
	Fn8678(m, b+912)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto m
	}
	e = I
n:
	if e == 0 {
		f = I
		goto o
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aM
o:
	if f == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(t)>>16) != f {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	J = c + aN
	K = t & 65535
	L = K << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bu
	cS = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cS
p:
	al = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = by
	Fn9881(m, b+896, b+608, b+592)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto q
	}
	g = N
r:
	if g == 0 {
		h = N
		goto s
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aQ
s:
	if h == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(u)>>16) != h {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	O = c + aR
	P = u & 65535
	Q = P << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bA
	cU = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cU
t:
	an = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	Fn10157(m, b+864, b+560, 263416, 3176016)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(ap+-1) {
		goto u
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto c
	}
b:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
v:
	m.G0 = b + 2960
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(cR)
	goto n
e:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bw
	Fn9162(m, b+752, b+624, 279368, 3175872)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto p
q:
	g = base.I32_trunc_sat_f64_u(cT)
	goto r
f:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	Fn9162(m, b+752, b+576, 245536, 3175944)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto t
c:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bG
	R = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH == 7 {
		goto w
	}
	i = R
x:
	if i == 0 {
		j = R
		goto y
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aV
y:
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(v)>>16) != j {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	S = c + aW
	T = v & 65535
	U = T << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	cW = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cW
z:
	C = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	aq = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	Fn9870(m, b+736, b+512, b+496, b+480)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(as+-1) {
		goto A
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		goto b
	}
B:
	V = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 7 {
		goto C
	}
	k = V
D:
	if k == 0 {
		l = V
		goto E
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a0
E:
	if l == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[19])))
	if int32(uint32(w)>>16) != l {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	W = c + a1
	X = w & 65535
	Y = X << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bQ
	cY = *(*float64)(unsafe.Add(a, uint32(W+Y+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cY
F:
	at = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	bT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	Fn10157(m, b+784, b+432, 128032, 3176232)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	Fn10157(m, b+768, b+416, 128016, 3176304)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	Fn9870(m, b+800, b+400, b+384, b+368)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b4
	x = 0
	y = Fn10106(m, x, 2)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b6
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b7 == 7 {
		goto G
	}
	n = x
H:
	if n == 0 {
		o = x
		goto I
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a6
I:
	if o == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[20])))
	if int32(uint32(z)>>16) != o {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + a7
	aa = z & 65535
	ab = aa << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b8
	c0 = *(*float64)(unsafe.Add(a, uint32(Z+ab+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = c0
J:
	E = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ce
	Fn9870(m, b+704, b+336, b+320, b+304)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ac = 0
	Fn10112(m, y, ac, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+y))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(y)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if ba == ac {
		goto K
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	Fn9166(m, b+752, b+272, 135176, b+256, 3176448, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bc == 0 {
		goto L
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9166(m, b+848, b+240, 158320, b+224, 3176520, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ax
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = co
	Fn9166(m, b+752, b+208, 111704, b+192, 3176592, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cq
	ad = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cr == 7 {
		goto M
	}
	p = ad
N:
	if p == 0 {
		q = ad
		goto O
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bf
O:
	if q == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[21])))
	if int32(uint32(A)>>16) != q {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ae = c + bg
	af = A & 65535
	ag = af << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cs
	c2 = *(*float64)(unsafe.Add(a, uint32(ae+ag+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = c2
P:
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	Fn9881(m, b+816, b+160, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bj == 0 {
		goto Q
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	Fn9166(m, b+752, b+128, 127960, b+112, 3176736, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cC
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	Fn9166(m, b+752, b+96, 127936, b+80, 3176808, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cG
	ah = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cH == 7 {
		goto R
	}
	r = ah
S:
	if r == 0 {
		s = ah
		goto T
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bm
T:
	if s == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[22])))
	if int32(uint32(B)>>16) != s {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ai = c + bn
	aj = B & 65535
	ak = aj << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cI
	c4 = *(*float64)(unsafe.Add(a, uint32(ai+ak+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = c4
l:
	G = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = H
	aD = 4681838158814380032
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto v
u:
	if ap == 0 {
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	aU = Fn10003(m, b+544)
	a = m.M
	if aU != 0 {
		goto b
	}
	goto c
w:
	i = base.I32_trunc_sat_f64_u(cV)
	goto x
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bK
	Fn9162(m, b+752, b+528, 264544, 3176088)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto z
A:
	if as == 0 {
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	aZ = Fn10003(m, b+464)
	a = m.M
	if aZ == 0 {
		goto b
	}
	goto B
C:
	k = base.I32_trunc_sat_f64_u(cX)
	goto D
h:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	Fn9162(m, b+752, b+448, 269176, 3176160)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto F
G:
	n = base.I32_trunc_sat_f64_u(cZ)
	goto H
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	Fn9162(m, b+752, b+352, 279064, 3176376)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto J
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	p = base.I32_trunc_sat_f64_u(c1)
	goto N
j:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	Fn9162(m, b+752, b+176, 277048, 3176664)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto P
R:
	r = base.I32_trunc_sat_f64_u(c3)
	goto S
k:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	Fn9162(m, b+752, b+64, 245008, 3176880)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aF, a, aG, aH, F, aI, aJ, aK, aL, aM, w, G, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, H, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, I, bb, bc, bd, be, bf, bg, bh, bi, J, K int32
	var c, L, bj, bk, bl int32
	var q, g, bm, bn, bo, r, bp, bq, h, br, bs, N, O, bt, bu, bv int64
	var bw, f, e, P, bx, by, bz, bA, Q, bB, bC, bD, bE, bF, d, R int64
	var S, bG, bH, bI, bJ, bK, T, j, U, V, W, X, bL, bM, Y, k int64
	var Z, aa, ab, ac, bN, bO, ad, l, ae, af, ag, ah, bP, bQ, x, bR int64
	var bS, bT, ai, n, aj, ak, al, am, bU, bV, an, o, ao, ap, aq, ar int64
	var bW, bX, as, p, at, au, av, aw, bY, bZ, ax, y, z, A, ay, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8 int64
	var i, az, b9, t, B, u, v, ca, cb, aA, cc, s, aB, cd, ce, aC float64
	var aD, cf, aE, C, D, E, cg float64
	_, _, _, _ = aO, aV, a9, ba
	aF = m.G0
	a = aF - 3440
	m.G0 = a
	if 33030144 <= uint32(a+1376) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aG-(a+1376)) < 131073 {
		goto g
	}
	Fn8678(m, a+1376)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = q
	g = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if g == q {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(l4)))
	if g != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto t
	}
s:
	F = base.I32_wrap_i64(g)
	if uint32(F&-5) < 3 {
		goto h
	}
	if F&-129 == 67 {
		goto h
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = g
	if 2 < uint64(g) {
		goto i
	}
	az = float64(0)
	if base.F64_gt(i, az)|base.F64_lt(i, az) != 1 {
		goto e
	}
	r = g
	t = i
j:
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = r
	if r == 0 {
		goto k
	}
	if r != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto k
	}
u:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bq
	Fn10157(m, a+1328, a+656, 221344, 2953104)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = h
	B = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = B
	br = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bs
	Fn10157(m, a+1216, a+640, 221368, 2953176)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = N
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bu
	Fn10157(m, a+1216, a+624, 211232, 2953248)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bw
	f = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	u = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	Fn10157(m, a+1216, a+608, 221392, 2953320)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	v = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	G = w + l1
	P = int64(*(*uint8)(unsafe.Add(b, uint32(G)+16)))
	ca = *(*float64)(unsafe.Add(b, uint32(G)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = P
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = P
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bz
	Fn1381(m, a+1216, a+592, a+576)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	cb = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	aO = base.B2i32(h == 0)
	if h == 0 {
		goto l
	}
	if h != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto l
	}
v:
	if base.I32_wrap_i64(h) != 33 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(b, _consts[23]))
	if aP != 0 {
		aA = float64(87872)
		goto x
	}
	aQ = Fn9374(m)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aA = base.F64_convert_i32_u(aQ)
x:
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = aA
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = Q
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Q
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bD
	Fn9164(m, a+1216, a+544, a+528)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
y:
	cc = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.F64_eq(cc, float64(0)) != 0 {
		goto z
	}
l:
	s = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	d = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	aV = base.B2i32(d == 0)
	if d == 0 {
		goto b
	}
	H = base.I32_trunc_sat_f64_u(s)
	if d != 7 {
		goto A
	}
	if H == 0 {
		goto b
	}
A:
	R = d & 4294967295
	if R != 33 {
		goto B
	}
	aW = *(*int32)(unsafe.Add(b, _consts[24]))
	if aW != 0 {
		aB = float64(87864)
		goto C
	}
	aX = Fn9372(m)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aB = base.F64_convert_i32_u(aX)
C:
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = aB
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = S
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = S
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bI
	Fn9164(m, a+1216, a+416, a+400)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.F64_eq(cd, float64(0)) != 0 {
		goto f
	}
b:
	a9 = base.B2i32(f == 0)
	if f == 0 {
		goto m
	}
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(u) != 0) != 1 {
		goto m
	}
	if f&4294967295 != 2 {
		goto D
	}
m:
	ba = base.B2i32(e == 0)
	if e == 0 {
		goto c
	}
	I = base.I32_trunc_sat_f64_u(v)
	if base.B2i32(e == 7)&base.B2i32(I == 0) != 0 {
		goto E
	}
	if e&4294967295 != 2 {
		goto F
	}
E:
	if e&7 != 2 {
		goto c
	}
	if I != 1 {
		goto c
	}
	if h == 0 {
		goto G
	}
	if h != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		goto d
	}
G:
	if d == 0 {
		goto c
	}
	if d != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto d
	}
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = x
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bR
	if 1 < uint64(x+-1) {
		goto H
	}
	aC = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto n
	}
o:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ax
	aE = float64(0)
	J = 0
I:
	if d == 0 {
		goto J
	}
	if d != 7 {
		C = s
		y = d
		goto p
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		C = s
		y = d
		goto p
	}
J:
	C = float64(0)
	y = 0
p:
	if f == 0 {
		goto K
	}
	if f != 7 {
		z = f
		D = u
		goto q
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		z = f
		D = u
		goto q
	}
K:
	z = 0
	D = float64(0)
q:
	if e == 0 {
		goto L
	}
	if e != 7 {
		A = e
		E = v
		goto r
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		A = e
		E = v
		goto r
	}
L:
	A = 0
	E = float64(0)
r:
	K = 5
	Fn9120(m, a+1312, K)
	b = m.M
	cg = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	c = w + base.I32_trunc_sat_f64_u(cg)
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(z)
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(bA)
	*(*uint8)(unsafe.Add(b, uint32(c)+17)) = uint8(J)
	*(*uint8)(unsafe.Add(b, uint32(c)+18)) = uint8(y)
	*(*uint8)(unsafe.Add(b, uint32(c)+20)) = uint8(A)
	*(*float64)(unsafe.Add(b, uint32(c)+32)) = aE
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = cb
	*(*float64)(unsafe.Add(b, uint32(c)+40)) = C
	*(*float64)(unsafe.Add(b, uint32(c)+48)) = D
	*(*float64)(unsafe.Add(b, uint32(c)+56)) = E
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(K)
	L = *(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[25])))
	if L != 0 {
		goto M
	}
	bj = Fn10115(m, 222032)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(bj)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ay
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b2
	Fn9394(m, a+1216, a+48, 2199912, a+32)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
N:
	bl = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bl == 0 {
		goto O
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b6
	Fn10004(m, l0, a+16, a)
	b = m.M
P:
	m.G0 = a + 3440
	return
a:
	return
f:
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ad
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = l
	ae = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ae
	af = 4686857979150991360
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = l
	ah = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = l
	Fn9118(m, a+1088, a+384, a+368, a+352, a+336)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bQ
	Fn10015(m, a+320)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if R != 2 {
		goto f
	}
	if H == 0 {
		goto b
	}
	goto f
h:
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = Y
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = k
	Z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = Z
	aa = 4686854680616108032
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = k
	ac = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = k
	Fn9118(m, a+1296, a+736, a+720, a+704, a+688)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bO
	Fn10015(m, a+672)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9120(m, a+1360, 2)
	b = m.M
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	r = bo
	t = b9
	goto j
i:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bn
	aI = Fn10003(m, a+752)
	b = m.M
	if aI != 0 {
		r = g
		t = i
		goto j
	}
	goto e
t:
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = 7
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = i
	goto i
z:
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = T
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = j
	U = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = U
	V = 4686855780127735808
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = j
	X = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = j
	Fn9118(m, a+1184, a+512, a+496, a+480, a+464)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bM
	Fn10015(m, a+448)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96968)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bF
	aT = *(*int32)(unsafe.Add(b, _consts[26]))
	Fn9034(m, a+1216, a+560, 11, aT)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto y
B:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bK
	a0 = *(*int32)(unsafe.Add(b, _consts[27]))
	Fn9034(m, a+1216, a+432, 9, a0)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.F64_eq(ce, float64(0)) != 0 {
		goto Q
	}
	goto b
d:
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = as
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = p
	at = 7
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = at
	au = 4686865125976571904
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = p
	aw = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	Fn9118(m, a+848, a+144, a+128, a+112, a+96)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bZ
	Fn10015(m, a+80)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = an
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = o
	ao = 7
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ao
	ap = 4686862652075409408
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = o
	ar = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	Fn9118(m, a+928, a+224, a+208, a+192, a+176)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bX
	Fn10015(m, a+160)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ai
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = n
	aj = 7
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aj
	ak = 4686860453052153856
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = n
	am = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = n
	Fn9118(m, a+1008, a+304, a+288, a+272, a+256)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bV
	Fn10015(m, a+240)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1368)))
	cf = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	aE = cf
	J = bc
	goto I
H:
	if x == 0 {
		goto o
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bT
	bb = Fn10003(m, a+64)
	b = m.M
	if bb == 0 {
		goto o
	}
	goto n
M:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(L)
	goto N
O:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b8
	goto P
}
func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, av, aw, ax, x, c, f, ay, g, r, az, y, z, A, aA int32
	var aB, aC, aD, B, h, aE, i, s, aF, C, D, E, aG, aH, aI, aJ int32
	var aK, aL, F, aM, aN, aO, j, aP, G, aQ, aR, aS, aT, H, k, aU int32
	var l, t, aV, I, J, K, aW, aX, aY, aZ, a0, a1, a2, L, n, a3 int32
	var o, u, a4, N, O, P, a5, a6, Q, a7, R, p, a8, q, v, a9 int32
	var S, T, U, ba, bb, V, e, W, bc, bd, be, bf int32
	var d, X, bg, bh, Y, bi, bj, bk, bl, bm, bn, Z, aa, ab, ac, bo int64
	var bp, ad, bq, br, bs, bt, bu, bv, ae, af, bw, bx, ag, by, bz, bA int64
	var bB, bC, ah, bD, bE, bF, bG, bH, bI, ai, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, w, b2, b3 int64
	var b4, aj, ak, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, al, cn, co, cp, cq, cr, cs, am, an, ct, cu int64
	var cv, ao, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK int64
	var cL, ap, cM, cN, aq, ar, cO, cP, as, at, cQ, cR, cS, cT, cU, cV float64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4 float64
	au = m.G0
	b = au - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+912)) < 131073 {
		goto e
	}
	Fn8678(m, b+912)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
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
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if X == d {
		goto f
	}
	if X != 7 {
		goto m
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto f
	}
m:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	Fn10157(m, b+2960, b+624, 271072, 3239088)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bj
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto n
	}
	f = x
o:
	if f == 0 {
		g = x
		goto p
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ay
p:
	if g == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(r)>>16) != g {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + az
	z = r & 65535
	A = z << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bl
	cN = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cN
q:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	ac = 4636948397587169280
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	Fn9870(m, b+704, b+592, b+576, b+560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ad+-1) {
		goto r
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto c
	}
s:
	B = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bs == 7 {
		goto t
	}
	h = B
u:
	if h == 0 {
		i = B
		goto v
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aE
v:
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[29])))
	if int32(uint32(s)>>16) != i {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + aF
	D = s & 65535
	E = D << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bt
	cP = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cP
w:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	Fn10157(m, b+880, b+512, 97528, 3239304)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	Fn1479(m, b+2960, b+496)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(ag+-1) {
		goto x
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto d
	}
y:
	H = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto z
	}
	k = H
A:
	if k == 0 {
		l = H
		goto B
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aU
B:
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[30])))
	if int32(uint32(t)>>16) != l {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + aV
	J = t & 65535
	K = J << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bZ
	cV = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cV
C:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b2
	if w == 0 {
		goto j
	}
	if w != 7 {
		goto D
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(cW) == 0 {
		goto j
	}
D:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	Fn10157(m, b+2960, b+448, 3152, 3239736)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aj
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	Fn9907(m, b+2960, b+432)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	aZ = Fn10129(m, b+416, 96584, 7)
	a = m.M
	if aZ != 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	a0 = Fn10129(m, b+400, 216, 6)
	a = m.M
	if a0 != 0 {
		goto b
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	a1 = Fn10129(m, b+384, 2856, 6)
	a = m.M
	if a1 != 0 {
		goto b
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	a2 = Fn10129(m, b+368, 96616, 6)
	a = m.M
	if a2 != 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cg
	L = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto E
	}
	n = L
F:
	if n == 0 {
		o = L
		goto G
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a3
G:
	if o == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[31])))
	if int32(uint32(u)>>16) != o {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	N = c + a4
	O = u & 65535
	P = O << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ci
	cY = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cY
H:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	a6 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	Q = c + a6
	cZ = *(*float64)(unsafe.Add(a, uint32(Q)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cZ
	al = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	cn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	Fn10157(m, b+2960, b+336, 275040, 3239880)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = co
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c0
	R = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto I
	}
	p = R
J:
	if p == 0 {
		q = R
		goto K
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a8
K:
	if q == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[32])))
	if int32(uint32(v)>>16) != q {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	S = c + a9
	T = v & 65535
	U = T << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cq
	c2 = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = c2
L:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn10157(m, b+800, b+304, 262944, 3240024)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	V = 2
	Fn9120(m, b+752, V)
	a = m.M
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	e = c + base.I32_trunc_sat_f64_u(c3)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Y)
	cv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cv)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ap
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = c4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if W != 0 {
		goto M
	}
	bc = Fn10115(m, 282568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(bc)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	cw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cy
	Fn9394(m, b+2960, b+288, 2218056, b+272)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
N:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cI
	Fn9933(m, b+2960, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
O:
	m.G0 = b + 2976
	return
a:
	return
j:
	Fn10017(m, 42, 96968)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96968)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = base.I32_trunc_sat_f64_u(cM)
	goto o
g:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	Fn9162(m, b+2960, b+608, 267904, 3239160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto q
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto O
r:
	if ad == 0 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	aC = Fn10003(m, b+544)
	a = m.M
	if aC != 0 {
		goto s
	}
	goto c
t:
	h = base.I32_trunc_sat_f64_u(cO)
	goto u
h:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	Fn9162(m, b+2960, b+528, 245536, 3239232)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto w
d:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	Fn10155(m, b+2960, b+176, 245448, 3239376, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	aL = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	F = c + aL
	cR = *(*float64)(unsafe.Add(a, uint32(F)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cQ
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(F)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	Fn10157(m, b+816, b+160, 275072, 3239448)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	Fn10155(m, b+784, b+144, 245536, 3239520, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	Fn10157(m, b+2960, b+128, 262944, 3239592)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cS
	Fn9120(m, b+736, 2)
	a = m.M
	cT = *(*float64)(unsafe.Add(a, uint32(b)+736))
	j = c + base.I32_trunc_sat_f64_u(cT)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ap
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aP)
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if G != 0 {
		goto P
	}
	aQ = Fn10115(m, 282544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aQ)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	Fn9394(m, b+2960, b+112, 2217984, b+96)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
Q:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	Fn9933(m, b+656, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	Fn10015(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if ag == 0 {
		goto d
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	aJ = Fn10003(m, b+480)
	a = m.M
	if aJ != 0 {
		goto y
	}
	goto d
P:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(G)
	goto Q
z:
	k = base.I32_trunc_sat_f64_u(cU)
	goto A
i:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	Fn9162(m, b+2960, b+464, 245536, 3239664)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto C
E:
	n = base.I32_trunc_sat_f64_u(cX)
	goto F
k:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ck
	Fn9162(m, b+2960, b+352, 245448, 3239808)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto H
I:
	p = base.I32_trunc_sat_f64_u(c1)
	goto J
l:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	Fn9162(m, b+2960, b+320, 245536, 3239952)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(W)
	goto N
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, l, n, h, t, ao, d, u, ap, aq, ar, o, as, at, v int32
	var p, e, w, au, av, aw, ax, x, ay, az, y, i, f, z, aA, aB int32
	var aC, aD, aE, aF, j, k, A, aG, aH, aI, aJ, q, aK, aL, B, r int32
	var g, C, aM, aN, aO int32
	var c, aP, aQ, aR, aS, aT, aU, D, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, E, F, a9, ba, bb, bc, G, H, bd, be int64
	var bf, bg, bh, bi, bj, bk, I, bl, bm, bn, J, bo, bp, bq, br, bs int64
	var K, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var L, bI, bJ, bK, bL, bM, N, bN, bO, bP, bQ, bR, bS, bT, s, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, O, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, P, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, Q, cC, cD int64
	var cE, cF, cG, R, cH, cI, cJ, cK, cL, S int64
	var T, U, V, W, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX float64
	var cY float64
	X = m.G0
	b = X - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+1184)) < 131073 {
		goto d
	}
	Fn8678(m, b+1184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aQ
	Fn10157(m, b+1168, b+928, 486000, 4342488)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	Fn9881(m, b+1040, b+912, b+896)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(D+-1) {
		goto i
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a6
	Fn9900(m, b+1136, b+816, b+800)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a8
	Fn10157(m, b+1024, b+784, 486032, 4342632)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	Fn9881(m, b+1024, b+768, b+752)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	Fn10157(m, b+1024, b+736, 486048, 4342704)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	Fn9881(m, b+1120, b+720, b+704)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	ak = Fn10129(m, b+688, 486016, 7)
	a = m.M
	if ak != 0 {
		goto j
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bi
	al = Fn10129(m, b+576, 486056, 10)
	a = m.M
	if al != 0 {
		goto k
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	am = Fn10129(m, b+416, 468040, 5)
	a = m.M
	if am == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(I+-1) {
		goto l
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto f
	}
g:
	q = Fn10106(m, 0, 2)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	Fn10157(m, b+1104, b+128, 486104, 4342992)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	Fn9881(m, b+1024, b+112, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	B = 2
	Fn9120(m, b+1088, B)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	g = r + base.I32_trunc_sat_f64_u(cX)
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cY
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cA)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cW
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	if C != 0 {
		goto m
	}
	aM = Fn10115(m, 486184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aM)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	Fn9394(m, b+1024, b+80, 2297688, b+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	Fn10112(m, q, 0, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(q)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9901(m, b+1024, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 3232
	return
a:
	return
c:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aY
	Fn10157(m, b+1152, b+864, 486016, 4342560)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a2
	Fn9881(m, b+1024, b+848, b+832)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
i:
	if D == 0 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aW
	ac = Fn10003(m, b+880)
	a = m.M
	if ac != 0 {
		goto e
	}
	goto c
f:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if s == 0 {
		goto h
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	x = base.I32_trunc_sat_f64_u(cS)
	if s != 7 {
		goto o
	}
	if x == 0 {
		goto h
	}
o:
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	Fn10157(m, b+1104, b+384, 486104, 4342848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b1
	Fn9881(m, b+1024, b+368, b+352)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	y = 2
	Fn9120(m, b+1088, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	f = i + base.I32_trunc_sat_f64_u(cU)
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cV
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(b2)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cT
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	if z != 0 {
		goto p
	}
	aA = Fn10115(m, 486152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aA)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	Fn9394(m, b+1024, b+336, 2297616, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
q:
	if base.I32_wrap_i64(s) != 72 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i+x)+12))
	if aC == 0 {
		goto s
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	Fn10157(m, b+1072, b+240, 111680, 4342920)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ce
	Fn9870(m, b+1024, b+224, b+208, b+192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
l:
	if I == 0 {
		goto g
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	ax = Fn10003(m, b+400)
	a = m.M
	if ax == 0 {
		goto g
	}
	goto f
k:
	o = Fn10106(m, 0, 2)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
	Fn10157(m, b+1104, b+560, 486104, 4342776)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bF
	Fn9881(m, b+1024, b+544, b+528)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	v = 2
	Fn9120(m, b+1088, v)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	e = p + base.I32_trunc_sat_f64_u(cQ)
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cR
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bG)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cP
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	if w != 0 {
		goto t
	}
	au = Fn10115(m, 486120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(au)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	Fn9394(m, b+1024, b+512, 2297544, b+496)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	Fn10112(m, o, 0, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(o)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = N
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	Fn9901(m, b+1024, b+464, b+448, b+432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
j:
	an = 0
	l = 2
	n = Fn10106(m, an, l)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bm
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	t = h + l1
	cM = *(*float64)(unsafe.Add(a, uint32(t)+136))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t)+144)))
	Fn9120(m, b+1088, l)
	a = m.M
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	d = h + base.I32_trunc_sat_f64_u(cN)
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cO
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cM
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	if u != 0 {
		goto v
	}
	ap = Fn10115(m, 486072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(ap)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	Fn9394(m, b+1024, b+672, 2297472, b+656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
w:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bs
	Fn10112(m, n, 0, b+640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(n)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = K
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	Fn9901(m, b+1024, b+624, b+608, b+592)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(u)
	goto w
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto u
h:
	Fn10017(m, 42, 97192)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(z)
	goto q
r:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	Fn10157(m, b+1056, b+304, 111680, 6244656)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	Fn9870(m, b+1024, b+288, b+272, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
s:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	j = Fn10049(m, aF, 72)
	a = m.M
	k = i + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	Fn10109(m, j, A, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(j)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	Fn9301(m, b+1024, b+160, b+144)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
m:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(C)
	goto n
}
func Fn2038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, aG, b, t, h, H, i, I, f, J, K, aH, u, aI, L, aJ int32
	var aK, aL, p, aM, aN, v, aO, N, w, aP, O, P, aQ, aR, Q, x int32
	var y, j, R, aS, aT, S, aU, T, aV, U, V, d, c, W, aW, aX int32
	var X, aY, aZ, a0, Y, Z, a1, aa, ab, ac, a2, z, A, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, ad, bd, be, bf, bg, bh, bi, bj, bk int32
	var q, ae, bl, af, B, bm, bn, bo, ag, bp, bq, ah, ai, C, aj, ak int32
	var br, D, bs, bt, bu, bv, bw, bx, by, bz, k, bA, al, bB, am, an int32
	var bC, bD int32
	var e, l, bE, bF, E, bG, bH, n, F, bI, bJ, r, ao, bK, bL, bM int64
	var bN, bO, bP, bQ, ap, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, aq int64
	var ar, b1, b2, as, b3, b4, b5, b6, at, b7, s, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, au, av, G, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, aw, g, ax, ay, cx, cy, cz, cA, cB int64
	var cC, cD, az int64
	var cE, cF, cG, aA, aB, cH, aC, aD, cI, aE, aF float64
	_, _, _, _, _, _, _, _ = aN, aP, aR, aS, a4, a7, a8, bw
	o = 0
	aG = m.G0
	b = aG - 816
	m.G0 = b
	t = l1 + 64
	h = l1 + 140
	H = -1
	i = o
	I = o
	f = o
	J = o
s:
	if H != 1 {
		goto t
	}
	d = i
	c = I
	W = J
u:
	if W != 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW == 1 {
		goto w
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aX + d
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	cE = *(*float64)(unsafe.Add(a, uint32(X)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	Fn9876(m, b+560, b+120, b+104, b+88, b+72)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	Fn9115(m, b+704, b+56)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ap
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 != 1 {
		q = f
		ae = 0
		goto h
	}
w:
	Y = f
x:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if a1 == Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bR == 38 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 1
A:
	z = t
B:
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	bS = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	A = *(*int32)(unsafe.Add(a, _consts[40]))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 != 1 {
		q = A
		ae = A
		goto h
	}
	Y = A
	goto x
i:
	m.G0 = b + 816
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aw
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = d
	cA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = cB
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = bz + -1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if k == by {
		goto c
	}
	bA = 0
	al = *(*int32)(unsafe.Add(a, _consts[42]))
	if al == bA {
		goto c
	}
	if uint32(k) < uint32(al) {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, _consts[43]))
	am = int32(uint32(k) >> 5)
	an = bB + am&134217472 + am&224
	cC = *(*int64)(unsafe.Add(a, uint32(an)))
	cD = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if cC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(cD^-1) == 0 {
		goto c
	}
C:
	bC = *(*int32)(unsafe.Add(a, _consts[44]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(k)>>9)))) = uint8(bD)
c:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*float64)(unsafe.Add(a, uint32(l0))) = aD
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = bx + -1
	goto i
D:
	if bp == 0 {
		goto b
	}
	goto j
a:
	bq = int32(m.ExcTag)
	cz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bq == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	Fn9150(m, b+528, b+40, b+24, ae)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+528))
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+704))
	B = af + base.I32_trunc_sat_f64_u(cI)
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bm) < 3 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bn) <= 2 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = *(*int64)(unsafe.Add(a, uint32(af+bo)+16))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
e:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(ay+-1) {
		goto H
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto j
	}
	goto b
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	K = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if K != 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= u {
		goto J
	}
	E = -2251799813685248
K:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	v = u
k:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	if v < 2 {
		F = -2251799813685248
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	n = *(*int64)(unsafe.Add(a, uint32(l1+aO)+176))
	if 18444492273895866367 < uint64(n) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
m:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	w = aH
M:
	aP = 0
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	P = O + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = P
	aQ = *(*int32)(unsafe.Add(a, _consts[45]))
	if O < aQ {
		T = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = h
	aR = 0
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	if Q <= x {
		R = x
		goto N
	}
	y = x
O:
	if y != 0 {
		goto P
	}
	j = 8
Q:
	if j < Q {
		y = j
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = j
	R = j
N:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[46]))
	S = Fn8674(m, aT, R*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[46])) = S
	if S != 0 {
		goto R
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	if K != 1 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	w = aK
	goto M
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	l = *(*int64)(unsafe.Add(a, uint32(l1+aI)+168))
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
		v = u
		goto k
	}
	if l&4398046511104 == 0 {
		E = l
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = h
	L = b + 592
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	v = aJ
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = h
	aL = m.G0
	p = aL - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(p))) = 33554836
	aM = *(*int32)(unsafe.Add(a, _consts[47]))
	aN = Fn9991(m, aM, 33554854, p)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto m
L:
	if n&4398046511104 == 0 {
		F = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = h
	N = b + 576
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	goto m
n:
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
	U = aV + T*164 + -164
	V = b + 332
	if V == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	d = w
	c = h
	W = 0
	goto u
R:
	aU = *(*int32)(unsafe.Add(a, _consts[41]))
	T = aU
	goto n
P:
	j = y << 1
	goto Q
T:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = a5 + -1
	bU = *(*int64)(unsafe.Add(a, _consts[48]))
	if bU != 38 {
		goto o
	}
	cG = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.I32_trunc_sat_f64_u(cG) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	bV = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	Fn10015(m, b+136)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
y:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = a2
	goto A
z:
	cF = *(*float64)(unsafe.Add(a, uint32(t)))
	aa = base.I32_trunc_sat_f64_u(cF)
	if aa != 0 {
		goto U
	}
	ab = 2
V:
	*(*int32)(unsafe.Add(a, _consts[40])) = ab
	if aa != 0 {
		goto W
	}
	ac = l1 + 48
X:
	z = ac
	goto B
U:
	ab = 1
	goto V
W:
	ac = t
	goto X
o:
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	a7 = 8
	bX = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bX
	a8 = 0
	bY = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b0
	Fn10157(m, b+736, b+312, 392, 4431264)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	ar = 4692645533481697280
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn9903(m, b+496, b+296, b+280)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(as+-1) {
		goto Y
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto g
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cr = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	Fn10015(m, b+152)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto f
g:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bc + d
	at = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	cH = *(*float64)(unsafe.Add(a, uint32(ad)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b7
	Fn10157(m, b+464, b+248, 222304, 4431336)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if s == 0 {
		goto Z
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if s != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aC) != 0 {
		goto q
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4692646083237511168
aa:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
ab:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	ce = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	Fn10157(m, b+640, b+216, 392, 4431408)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if cg&4294967167 != 67 {
		goto ac
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ci
ad:
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = av
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4692645808359604224
	cl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	Fn10143(m, b+608, 5, b+352)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if bh != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
Y:
	if as == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	bb = Fn10003(m, b+264)
	a = m.M
	if bb != 0 {
		goto p
	}
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	ca = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	Fn9072(m, b+448, b+232)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto ab
q:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	if s&4294967167 != 67 {
		goto af
	}
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	Fn9072(m, b+432, b+200)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	Fn9166(m, b+336, b+184, 392, b+168, 4431480, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto p
d:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	goto e
G:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+804)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
		ag = b + 512
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
H:
	if ay == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	bp = Fn10003(m, b+8)
	a = m.M
	goto D
E:
	ah = int32(cz)
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	C = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = b + 332
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ak == 0 {
		goto r
	}
	if aj == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if br == aj {
		goto ag
	}
	D = 0
ah:
	if D != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(b)+812))
		bt = *(*int32)(unsafe.Add(a, uint32(b)+808))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+804))
		H = D
		i = bt
		I = bs
		f = bu
		J = ai
		goto s
	}
	Fn66(m, C, ai)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	D = ak
	goto ah
}
func Fn2193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aO, b, aP, aQ, aR, aS, H, c, I, aT, f, n, aU, d, J, aV int32
	var aW, aX, aY, aZ, o, K, L, z, a0, a1, a2, N, a3, O, A, a4 int32
	var a5, a6, a7, a8, p, P, a9, g, ba, q, B, bb, Q, R, S, T int32
	var bc, r, U, bd, h, be, s, C, bf, V, W, X, Y, bg, Z, i int32
	var bh, t, D, bi, aa, ab, ac, bj, bk, ad, j, bl, u, E, bm, ae int32
	var af, ag, bn, bo, v, ah, bp, k, bq, w, F, br, ai, aj, ak, al int32
	var bs, x, am, bt, l, bu, y, G, bv, an, ao, ap, aq, bw, bx, by int32
	var bz, bA, bB, bC, bD int32
	var e, ar, bE, bF, as, bG, bH, at, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, au, bR, bS, bT, bU, av, bV, bW, bX, bY, bZ, b0, b1, aw, ax int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ay, az, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, aA, cx, cy, cz, cA, cB, cC, cD, cE, cF, aB, cG, cH, cI, cJ int64
	var cK, cL, aC, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, aD, c1, c2, c3, c4, c5, c6, c7, c8, c9, aE, da, db, dc int64
	var dd int64
	var aF, aG, aH, de, aI, aJ, df, aK, aL, aM, aN, dg, dh, di, dj, dk float64
	var dl, dm, dn, do, dp float64
	aO = m.G0
	b = aO - 2784
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aP-(b+688)) < 131073 {
		goto g
	}
	Fn8678(m, b+688)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ar+-1) {
		goto v
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 721168)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	Fn8752(m, b+672, b+528)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn10106(m, H, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+I))) = H
	aH = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aH
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = at
	bI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bK
	Fn9212(m, b+2768, b+512, b+496)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bM
	f = b + 608
	n = b + 480
	aU = m.G0
	d = aU - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if J == 6 {
		goto w
	}
	if J != 33 {
		goto x
	}
	bN = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bO
	Fn8721(m, d+32, d+16)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bQ
	Fn8779(m, f, d)
	a = m.M
j:
	m.G0 = d + 48
	au = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(au+-1) {
		goto y
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243880)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if ar == 0 {
		goto i
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	aR = Fn10003(m, b+544)
	a = m.M
	if aR == 0 {
		goto i
	}
	goto h
w:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	de = *(*float64)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(de))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[50]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(aX)>>4) & 1)
	goto j
x:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto j
k:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aH
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	Fn9894(m, b+656, b+448, b+432, b+416, b+400)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	o = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if o < 6 {
		goto b
	}
	if o&2147483519 == 67 {
		goto b
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+656))
	K = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(df) != K) == K {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l3)))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if ax != 1 {
		goto z
	}
	if aw != 1 {
		goto c
	}
	if base.F64_ne(aL, aK) != 0 {
		goto c
	}
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a8 == 0 {
		goto A
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	p = 0
	P = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+P))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(P)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a9 == p {
		goto B
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+672))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if cw == 7 {
		goto C
	}
	g = 0
D:
	if g == 0 {
		q = p
		goto E
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	q = ba
E:
	if q == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[51])))
	if int32(uint32(B)>>16) != q {
		goto m
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bb = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Q = c + bb
	R = B & 65535
	S = 3
	T = R << (uint(S) % 32)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(Q+T+B&65528)+8)) = dh
	*(*uint8)(unsafe.Add(a, uint32(Q+R+T&524224))) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < uint32(S) {
		goto n
	}
	Fn10056(m, g)
	a = m.M
n:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cE
	r = 0
	U = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+U))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(U)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bd == r {
		goto F
	}
	di = *(*float64)(unsafe.Add(a, uint32(l0)))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cF == 7 {
		goto G
	}
	h = 0
H:
	if h == 0 {
		s = r
		goto I
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	s = be
I:
	if s == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[52])))
	if int32(uint32(C)>>16) != s {
		goto o
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bf = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	V = c + bf
	W = C & 65535
	X = 3
	Y = W << (uint(X) % 32)
	dj = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(V+Y+C&65528)+8)) = dj
	*(*uint8)(unsafe.Add(a, uint32(V+W+Y&524224))) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < uint32(X) {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 0
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aC
	Z = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l0)))
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cM == aC {
		goto J
	}
	i = Z
K:
	if i == 0 {
		t = Z
		goto L
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	t = bh
L:
	if t == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[53])))
	if int32(uint32(D)>>16) != t {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aa = c + bi
	ab = D & 65535
	ac = ab << 3
	*(*int64)(unsafe.Add(a, uint32(aa+ac+D&65528)+8)) = 0
	bj = 7
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))) = uint8(bj)
	Fn10056(m, i)
	a = m.M
M:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4694439661580320768
	ad = 0
	dl = *(*float64)(unsafe.Add(a, uint32(l0)))
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cT == 7 {
		goto N
	}
	j = ad
O:
	if j == 0 {
		u = ad
		goto P
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	u = bl
P:
	if u == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[54])))
	if int32(uint32(E)>>16) != u {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ae = c + bm
	af = E & 65535
	ag = af << 3
	*(*int64)(unsafe.Add(a, uint32(ae+ag+E&65528)+8)) = 4694439661580320768
	bn = 195
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))) = uint8(bn)
	Fn10056(m, j)
	a = m.M
Q:
	cY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cZ
	v = 0
	ah = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ah)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bp == v {
		goto R
	}
	dm = *(*float64)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if c0 == 7 {
		goto S
	}
	k = 0
T:
	if k == 0 {
		w = v
		goto U
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	w = bq
U:
	if w == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[55])))
	if int32(uint32(F)>>16) != w {
		goto s
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	br = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ai = c + br
	aj = F & 65535
	ak = 3
	al = aj << (uint(ak) % 32)
	dn = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(ai+al+F&65528)+8)) = dn
	*(*uint8)(unsafe.Add(a, uint32(ai+aj+al&524224))) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < uint32(ak) {
		goto t
	}
	Fn10056(m, k)
	a = m.M
t:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c8
	x = 0
	am = Fn10106(m, x, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+am))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(am)
	bt = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bt == x {
		goto V
	}
	do = *(*float64)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if c9 == 7 {
		goto W
	}
	l = 0
X:
	if l == 0 {
		y = x
		goto Y
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	y = bu
Y:
	if y == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[56])))
	if int32(uint32(G)>>16) != y {
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bv = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	an = c + bv
	ao = G & 65535
	ap = 3
	aq = ao << (uint(ap) % 32)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(an+aq+G&65528)+8)) = dp
	*(*uint8)(unsafe.Add(a, uint32(an+ao+aq&524224))) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < uint32(ap) {
		goto f
	}
	Fn10056(m, l)
	a = m.M
f:
	m.G0 = b + 2784
	return
y:
	if au == 0 {
		goto l
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bS
	aY = Fn10003(m, b+464)
	a = m.M
	if aY == 0 {
		goto l
	}
	goto k
c:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	Fn10157(m, b+640, b+320, 376, 5474832)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	N = o + -6
	if 27 < uint32(N) {
		goto d
	}
	if int32(1)<<(uint(N)%32)&134217731 == 0 {
		goto d
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cd
	Fn8763(m, b+576, b+304)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+648))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+640))
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if az != 1 {
		goto Z
	}
	if ay != 1 {
		goto e
	}
	if base.F64_eq(aM, aN) != 0 {
		goto d
	}
e:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ct
	goto b
z:
	L = base.I32_wrap_i64(aw)
	z = base.I32_wrap_i64(ax)
	if z&-129 != 67 {
		goto aa
	}
	if L&-129 == 67 {
		goto ab
	}
aa:
	if z != L {
		goto c
	}
	if z != 4 {
		goto ac
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	a0 = Fn10146(m, b+384, b+368)
	a = m.M
	if a0 != 0 {
		goto c
	}
	goto b
ab:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	a1 = Fn10130(m, b+352, b+336)
	a = m.M
	if a1 != 0 {
		goto b
	}
	goto c
ac:
	if base.I32_trunc_sat_f64_u(aL) != base.I32_trunc_sat_f64_u(aK) {
		goto c
	}
	goto b
d:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cn
	Fn8763(m, b+560, b+224)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	Fn9299(m, b+2768, b+208, b+192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto e
Z:
	O = base.I32_wrap_i64(ay)
	A = base.I32_wrap_i64(az)
	if A&-129 != 67 {
		goto ad
	}
	if O&-129 == 67 {
		goto ae
	}
ad:
	if A != O {
		goto e
	}
	if A != 4 {
		goto af
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ch
	a4 = Fn10146(m, b+288, b+272)
	a = m.M
	if a4 == 0 {
		goto d
	}
	goto e
ae:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	a5 = Fn10130(m, b+256, b+240)
	a = m.M
	if a5 == 0 {
		goto e
	}
	goto d
af:
	if base.I32_trunc_sat_f64_u(aM) == base.I32_trunc_sat_f64_u(aN) {
		goto d
	}
	goto e
V:
	Fn10017(m, 42, 96824)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn10017(m, 42, 96824)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 43, 262008)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	g = base.I32_trunc_sat_f64_u(dg)
	goto D
m:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	Fn9166(m, b+2768, b+176, 243488, b+160, 5474904, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto n
G:
	h = base.I32_trunc_sat_f64_u(di)
	goto H
o:
	cG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	Fn9166(m, b+2768, b+144, 720848, b+128, 5474976, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto p
J:
	i = base.I32_trunc_sat_f64_u(dk)
	goto K
q:
	cN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	Fn9166(m, b+2768, b+112, 720872, b+96, 5475048, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto M
N:
	j = base.I32_trunc_sat_f64_u(dl)
	goto O
r:
	cU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	Fn9166(m, b+2768, b+80, 368, b+64, 5475120, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto Q
S:
	k = base.I32_trunc_sat_f64_u(dm)
	goto T
s:
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	Fn9166(m, b+2768, b+48, 243488, b+32, 5475192, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto t
W:
	l = base.I32_trunc_sat_f64_u(do)
	goto X
u:
	da = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	Fn9166(m, b+2768, b+16, 720848, b, 5475264, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, b, at, au, av, i, n, u, aw, D, v, w, d, E, ax, ay int32
	var F, az, aA, x, aB, aC, aD, G, aE, o, H, aF, aG, aH, I, aI int32
	var aJ, aK, aL, J, aM, aN, K, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ int32
	var c, a0, a1, L, a2, a3, a4, a5, N, q, j, a6, y, O, a7, a8 int64
	var z, a9, ba, A, k, P, Q, bb, bc, e, bd, be, bf, bg, bh, bi int64
	var bj, bk, R, bl, r, bm, bn, S, T, bo, bp, U, bq, br, V, bs int64
	var W, X, s, bt, bu, bv, bw, bx, by, Y, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var Z, g, bV, aa, bW, bX, bY, bZ, b0, ab, ac, b1, b2, ad, ae, h int64
	var b3, b4, af, b5, b6, b7, b8, b9, ag, ah, p, ca, cb, l, ai, aj int64
	var ak, cc, cd, ce, cf, cg, ch int64
	var al, am, t, ci, an, cj, B, C, ck, ao, ap, f, cl, aq, ar, cm float64
	var cn, co, cp, cq, cr, cs float64
	as = m.G0
	b = as - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(at-(b+1200)) < 131073 {
		goto j
	}
	Fn8678(m, b+1200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn2646(m, b+1184, b+656)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	n = i + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	al = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = al
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = base.I64_extend_i32_u(u)
	if u == 72 {
		goto n
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	Fn9115(m, b+1152, b+640)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a5
	Fn10116(m, b+624)
	a = m.M
n:
	D = base.I32_trunc_sat_f64_u(al)
	v = i + D
	am = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	N = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	w = base.I32_wrap_i64(N)
	d = 0
	q = 0
	t = float64(0)
e:
	if u != 72 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E <= d {
		goto f
	}
	if uint32(E) <= uint32(d) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ax) <= uint32(d) {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(i+ay+d<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto p
	}
	B = base.F64_reinterpret_i64(j)
	z = 1
k:
	o = d + 1
	f = B
	e = z
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = f
	if N != 1 {
		goto q
	}
	if e != 1 {
		goto b
	}
	if base.F64_ne(am, f) != 0 {
		goto b
	}
c:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	J = i + aL
	cm = *(*float64)(unsafe.Add(a, uint32(J)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	V = int64(*(*uint8)(unsafe.Add(a, uint32(J)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	Fn10157(m, b+3248, b+400, 128752, 2701608)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = X
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	Fn9933(m, b+3248, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	K = 1
r:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if bz != 0 {
		goto s
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(cn) == 0 {
		goto t
	}
s:
	Fn10117(m)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	Fn9116(m, b+3248, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
t:
	if K == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP == 0 {
		goto v
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	Fn10004(m, l0, b+16, b)
	a = m.M
w:
	m.G0 = b + 3264
	return
a:
	return
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q
	K = 0
	goto r
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	Fn9207(m, b+3248, b+608)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	C = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	x = i + base.I32_trunc_sat_f64_u(ck)
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aB) < 3 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(aC) <= 2 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(i+aD)+16))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(Q+-1) {
		goto y
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		o = d
		f = C
		e = A
		goto g
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(D)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	Fn9424(m, b+3248, b+576, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	B = cj
	z = a8
	goto k
p:
	if j&4398046511104 == 0 {
		goto z
	}
	F = b + 3248
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	an = ci
	y = a6
A:
	if base.I32_wrap_i64(y) != 0 {
		B = an
		z = y
		goto k
	}
	goto d
z:
	an = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	y = int64(uint64(j)>>43) & 255
	goto A
h:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = P
	goto i
x:
	if k&4398046511104 != 0 {
		G = b + 1008
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
y:
	if Q == 0 {
		o = d
		f = C
		e = A
		goto g
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	aE = Fn10003(m, b+592)
	a = m.M
	if aE != 0 {
		goto f
	}
	o = d
	f = C
	e = A
	goto g
b:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	I = i + aH
	cl = *(*float64)(unsafe.Add(a, uint32(I)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cl
	R = int64(*(*uint8)(unsafe.Add(a, uint32(I)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bl
	Fn10157(m, b+1072, b+496, 6328, 2701536)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	bo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	Fn9876(m, b+992, b+480, b+464, b+448, b+432)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(U+-1) {
		goto B
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		d = o
		q = e
		t = f
		goto e
	}
	goto c
q:
	H = base.I32_wrap_i64(e)
	if w&-129 != 67 {
		goto C
	}
	if H&-129 == 67 {
		goto D
	}
C:
	if w != H {
		goto b
	}
	if w != 4 {
		goto E
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bg
	aF = Fn10146(m, b+560, b+544)
	a = m.M
	if aF != 0 {
		goto b
	}
	goto c
D:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	aG = Fn10130(m, b+528, b+512)
	a = m.M
	if aG != 0 {
		goto c
	}
	goto b
E:
	if base.I32_trunc_sat_f64_u(am) != base.I32_trunc_sat_f64_u(f) {
		goto b
	}
	goto c
B:
	if U == 0 {
		d = o
		q = e
		t = f
		goto e
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	aK = Fn10003(m, b+416)
	a = m.M
	if aK == 0 {
		d = o
		q = e
		t = f
		goto e
	}
	goto c
v:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	goto w
u:
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bG&4294967167 != 67 {
		goto F
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bI
G:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	co = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	Fn10157(m, b+1168, b+272, 97528, 2701680)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if bO&4294967167 != 67 {
		goto H
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bQ
I:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bU
	cp = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cp
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	Fn8818(m, b+3248, b+240, b+224, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = cq
	if aa&4294967167 != 67 {
		goto J
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
K:
	cr = *(*float64)(unsafe.Add(a, uint32(b)+912))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	ab = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ab == 0 {
		goto L
	}
	if ab != 7 {
		goto l
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cs) != 0 {
		goto l
	}
L:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
M:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	Fn8818(m, b+3248, b+160, b+144, b+128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = af
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b5
	if af&4294967167 != 67 {
		goto N
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = b7
m:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ah
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4683594078883938304
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4683580334988591104
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4683597377418821632
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4683594628639752192
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	Fn10143(m, b+1040, 9, b+736)
	a = m.M
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	ak = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn9125(m, b+720, b+96, b+80, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	Fn10015(m, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	Fn9072(m, b+3248, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto G
H:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	Fn9072(m, b+3248, b+256)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto I
J:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bZ
	Fn9072(m, b+912, b+192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto K
l:
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	Fn10157(m, b+3248, b+176, 97528, 2701752)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	goto M
N:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	Fn9072(m, b+3248, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, ay, az, aA, K, g, h, aB, i, w, aC, L, N, O, aD int32
	var aE, P, c, j, aF, k, x, aG, Q, R, S, aH, aI, aJ, T, l int32
	var aK, n, y, aL, U, V, W, aM, X, o, aN, p, z, aO, Y, Z int32
	var aa, aP, aQ, aR, aS, aT, A, aU, e, aV, aW, aX, aY, aZ, a0, B int32
	var a1, C, a2, a3, ab, a4, a5, a6, a7, ac, f, a8, q, D, a9, ad int32
	var ae, af, ag, ba, bb, bc int32
	var d, bd, be, bf, bg, bh, bi, E, F, bj, bk, bl, bm, bn, bo, bp int64
	var bq, G, H, ah, ai, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, aj, bF, bG, bH, I, bI, ak, bJ, bK, al, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, am, an, ao, r, bU, bV, bW, bX, bY, bZ int64
	var ap, b0, b1, b2, J, b3, aq, s, b4, b5, b6, b7, b8, b9, ca, cb int64
	var t, ar, cc, cd, ce, u, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, as, cr, cs, v, ct, cu, cv, cw, cx, cy, at, cz, cA, cB int64
	var cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, au, av, aw float64
	var cS, cT, cU, cV, cW float64
	ax = m.G0
	b = ax - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ay-(b+960)) < 131073 {
		goto c
	}
	Fn8678(m, b+960)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	aA = Fn10129(m, b+672, 6328, 7)
	a = m.M
	if aA == 0 {
		goto k
	}
	K = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf == 7 {
		goto l
	}
	h = K
m:
	if h == 0 {
		i = K
		goto n
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = aB
n:
	if i == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[57])))
	if int32(uint32(w)>>16) != i {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	L = g + aC
	N = w & 65535
	O = N << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bg
	cG = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = cG
o:
	E = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = F
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	Fn9870(m, l0, b+640, b+624, b+608)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
p:
	m.G0 = b + 3024
	return
a:
	return
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bn == 7 {
		goto s
	}
	j = P
t:
	if j == 0 {
		k = P
		goto u
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aF
u:
	if k == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[58])))
	if int32(uint32(x)>>16) != k {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	Q = c + aG
	R = x & 65535
	S = R << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bo
	cI = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = cI
v:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	Fn10157(m, b+912, b+576, 433736, 4243992)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	br = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	Fn9870(m, b+896, b+560, b+544, b+528)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto w
	}
	l = T
x:
	if l == 0 {
		n = T
		goto y
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aK
y:
	if n == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[59])))
	if int32(uint32(y)>>16) != n {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	U = c + aL
	V = y & 65535
	W = V << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bw
	cK = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = cK
z:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bA
	X = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bB == 7 {
		goto A
	}
	o = X
B:
	if o == 0 {
		p = X
		goto C
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aN
C:
	if p == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[60])))
	if int32(uint32(z)>>16) != p {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Y = c + aO
	Z = z & 65535
	aa = Z << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bC
	cM = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = cM
D:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bF
	if base.I32_wrap_i64(aj) != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	cN = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cN))))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aQ)
	A = b + 912
h:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cO = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cO, float64(-1))
F:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	Fn9878(m, b+864, b+416, b+400)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = c + l1
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	cP = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cP
	bS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	Fn10157(m, b+3008, b+384, 97528, 4244208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	aW = Fn10129(m, b+368, 100008, 17)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(aW)
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bW
	Fn9870(m, b+3008, b+352, b+336, b+320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(l1)
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	cQ = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cQ
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	Fn10157(m, b+3008, b+304, 146936, 4244280)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b0
	if base.I32_wrap_i64(ap) != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cR = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cR))))
	au = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = au
	aw = au
H:
	B = base.F64_eq(aw, float64(0))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(B)
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aq
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b6
	Fn9870(m, b+3008, b+272, b+256, b+240)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b8
	C = Fn10106(m, 0, 2)
	a = m.M
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	cS = *(*float64)(unsafe.Add(a, uint32(e)+152))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cS
	cb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b9
	cT = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cT
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ar
	cc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ce
	Fn9870(m, b+816, b+224, b+208, b+192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	cf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
	Fn9876(m, b+720, b+176, b+160, b+144, b+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	ab = 0
	Fn10112(m, C, ab, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+C))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(C)
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if a4 == ab {
		goto r
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	Fn9166(m, b+3008, b+96, 146936, b+80, 4244352, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	as = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	cU = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cU
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = as
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	ct = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	Fn9870(m, b+3008, b+64, b+48, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cx
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if a7 == 0 {
		goto q
	}
	ac = 0
	cV = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if cy == 7 {
		goto I
	}
	f = ac
J:
	if f == 0 {
		q = ac
		goto K
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	q = a8
K:
	if q == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[61])))
	if int32(uint32(D)>>16) != q {
		goto j
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+888))
	a9 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ad = c + a9
	ae = D & 65535
	af = 3
	ag = ae << (uint(af) % 32)
	cW = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(ad+ag+D&65528)+8)) = cW
	*(*uint8)(unsafe.Add(a, uint32(ad+ae+ag&524224))) = uint8(at)
	if uint32(base.I32_wrap_i64(at)) < uint32(af) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	goto p
l:
	h = base.I32_trunc_sat_f64_u(cF)
	goto m
d:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	Fn9162(m, b+3008, b+656, 6328, 4243848)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto o
s:
	j = base.I32_trunc_sat_f64_u(cH)
	goto t
e:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bq
	Fn9162(m, b+3008, b+592, 469808, 4243920)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
w:
	l = base.I32_trunc_sat_f64_u(cJ)
	goto x
f:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	Fn9162(m, b+3008, b+512, 469752, 4244064)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto z
A:
	o = base.I32_trunc_sat_f64_u(cL)
	goto B
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	Fn9162(m, b+3008, b+496, 469752, 4244136)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto D
E:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	Fn9872(m, b+3008, b+480)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bI
	if base.I32_wrap_i64(I) != 4 {
		goto L
	}
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	Fn9070(m, b+880, 1, b+448, b+432)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto F
L:
	if I == 1 {
		A = b + 912
		goto h
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	Fn9067(m, b+3008, b+464)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	A = b + 3008
	goto h
M:
	if base.I32_wrap_i64(J) != 1 {
		B = 0
		goto i
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(av) == 0)
	goto i
G:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	Fn9872(m, b+3008, b+288)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b3
	av = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if J != 1 {
		goto M
	}
	aw = av
	goto H
I:
	f = base.I32_trunc_sat_f64_u(cV)
	goto J
j:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	Fn9166(m, b+3008, b+16, 469768, b, 4244424, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ax, a, ay, az, aA, aB, aC, e, F, o, G, k, s, H, aD, aE int32
	var I, aF, aG, t, J, K, f, u, aH, aI, aJ, L, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, N, O, i, aS, aT, aU, aV, aW, aX, P, d, aY int32
	var Q, aZ, a0, a1, a2, a3, a4 int32
	var c, a5, a6, a7, a8, a9, ba, g, R, S, bb, T, bc, U, V, bd int64
	var be, v, W, bf, h, bg, w, X, bh, bi, x, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, y, Y int64
	var bC, bD, bE, l, bF, bG, z, Z, aa, bH, bI, A, bJ, bK, bL, bM int64
	var bN, ab, ac, p, bO, bP, ad, bQ, bR, q, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, ae, af, ag, ah, b0, ai, aj, ak, al, am, b1, b2, b3, b4 int64
	var an, b5, b6, b7, r, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var ao, cj, ap, j, aq, ar, ck, cl, cm, cn int64
	var co, cp, n, cq, as, cr, B, at, cs, ct, C, cu, au, D, av, E float64
	var cv, cw, cx, aw, cy, cz, cA, cB float64
	ax = m.G0
	a = ax - 3216
	m.G0 = a
	if 33030144 <= uint32(a+1152) {
		goto h
	}
	ay = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ay-(a+1152)) < 131073 {
		goto h
	}
	Fn8678(m, a+1152)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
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
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a6
	Fn10157(m, a+1104, a+656, 710072, 5590752)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a8
	Fn9551(m, a+1120, a+640)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ba
	aC = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	co = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	F = base.I32_trunc_sat_f64_u(co)
	o = e + F
	G = *(*int32)(unsafe.Add(b, uint32(o)))
	if G < 1 {
		goto i
	}
	k = aC
	s = e
	H = G
q:
	if uint32(H) <= uint32(k) {
		goto d
	}
	aD = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aD) <= uint32(k) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(o)+4))
	g = *(*int64)(unsafe.Add(b, uint32(s+aE)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = g
e:
	S = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bb
	if base.I32_wrap_i64(S) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(F)
	T = 72
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = T
	bc = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bc
	Fn9424(m, a+1072, a+624, k)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
s:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = V
	bd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = be
	Fn10157(m, a+1040, a+608, 710072, 5590824)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if v == 0 {
		goto t
	}
	cp = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	t = base.I32_trunc_sat_f64_u(cp)
	if v != 7 {
		goto j
	}
	if t != 0 {
		goto j
	}
t:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = W
u:
	y = 0
	at = float64(0)
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if Y == y {
		l = y
		C = at
		goto k
	}
	if Y != 7 {
		goto v
	}
	cs = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.I32_trunc_sat_f64_u(cs) == 0 {
		l = y
		C = at
		goto k
	}
v:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bD
	Fn10157(m, a+3200, a+480, 721928, 5590896)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	ct = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	l = bE
	C = ct
k:
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = l
	if l == 0 {
		goto b
	}
	if l != 7 {
		goto w
	}
	cu = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		goto b
	}
w:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bG
	Fn10157(m, a+3200, a+464, 731648, 5590968)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = z
	au = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = au
	if z == 0 {
		goto b
	}
	if z != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(au) == 0 {
		goto b
	}
x:
	Z = 4694563081760538624
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aa
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aa
	Fn9886(m, a+3200, a+448, a+432)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	A = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = A
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = D
	if 1 < uint64(A+-1) {
		goto y
	}
	av = float64(0)
	if base.F64_gt(D, av)|base.F64_lt(D, av) == 1 {
		goto l
	}
b:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if ce&4294967167 != 67 {
		goto z
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = cg
m:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4694722923263426560
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cj
	cB = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 4694722648385519616
	Fn10143(m, a+992, 3, a+864)
	b = m.M
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ap
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = j
	aq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = j
	ar = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	ck = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cl
	Fn9118(m, a+848, a+64, a+48, a+32, a+16)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a))) = cn
	Fn10015(m, a)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 37
	E = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = E
	i = e + l1
	bL = int64(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bL
	cv = *(*float64)(unsafe.Add(b, uint32(i)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = cv
	bM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bN
	Fn10157(m, a+3200, a+400, 710072, 5591040)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ac
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ab
	Fn9870(m, a+976, a+384, a+368, a+352)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ad = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ad
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = E
	bQ = int64(*(*uint8)(unsafe.Add(b, uint32(i)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ad
	cw = *(*float64)(unsafe.Add(b, uint32(i)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bQ
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = cw
	bR = int64(*(*uint8)(unsafe.Add(b, uint32(i)+1616)))
	cx = *(*float64)(unsafe.Add(b, uint32(i)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bR
	Fn9120(m, a+1024, 2)
	b = m.M
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bX
	Fn9876(m, a+3200, a+336, a+320, a+304, a+288)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bZ
	ae = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = af
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ag
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ah
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b0
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ai
	aw = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	Fn8869(m, a+3200, a+272, a+256, a+240)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aj = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ak
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = al
	am = 7
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = am
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	cy = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	aW = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(aw))))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = am
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b3
	Fn8869(m, a+992, a+224, a+208, a+192)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	P = 4
	Fn9120(m, a+960, P)
	b = m.M
	cz = *(*float64)(unsafe.Add(b, uint32(a)+960))
	d = e + base.I32_trunc_sat_f64_u(cz)
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = cy
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(ai)
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = aw
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = base.F64_convert_i32_u(aW)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(b1)
	aY = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(aY)
	cA = *(*float64)(unsafe.Add(b, uint32(a)+992))
	*(*float64)(unsafe.Add(b, uint32(d)+48)) = cA
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*uint8)(unsafe.Add(b, uint32(d)+19)) = uint8(b4)
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(P)
	Q = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[64])))
	if Q != 0 {
		goto A
	}
	aZ = Fn10115(m, 753920)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(aZ)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = an
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b7
	Fn9394(m, a+3200, a+176, 2499360, a+160)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
B:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = r
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = r
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cd
	Fn9876(m, l0, a+144, a+128, a+112, a+96)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.G0 = a + 3216
	return
d:
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = R
	goto e
r:
	if g&4398046511104 != 0 {
		I = a + 3200
		*(*int64)(unsafe.Add(b, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
j:
	J = base.I32_wrap_i64(v)
	if J != 72 {
		goto C
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if bf != 1 {
		goto f
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(n)
D:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(n, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	u = e + t
	aH = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(aH) <= uint32(f) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(aI) <= uint32(f) {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(u)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+aJ+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	x = 1
	B = base.F64_reinterpret_i64(h)
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = B
g:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bB
	goto u
f:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bx
	Fn9878(m, a+3200, a+560, a+544)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bz
	goto g
C:
	if J&-129 != 67 {
		goto f
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if bn != 1 {
		goto f
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = br
	Fn9060(m, a+3200, a+592, a+576)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bt
	goto g
n:
	if base.F64_gt(n, float64(0)) != 0 {
		goto F
	}
	K = 0
G:
	f = K
	goto D
F:
	K = -1
	goto G
o:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bm
	Fn9878(m, a+1008, a+528, a+512)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(t)
	X = 72
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = X
	bh = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bh
	Fn9424(m, a+3200, a+496, f)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	cr = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	x = bi
	B = cr
	goto p
E:
	if h&4398046511104 == 0 {
		goto H
	}
	L = a + 3200
	*(*int64)(unsafe.Add(b, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	cq = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	w = bg
	as = cq
I:
	if base.I32_wrap_i64(w) != 0 {
		x = w
		B = as
		goto p
	}
	goto c
H:
	w = int64(uint64(h)>>43) & 255
	as = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto I
l:
	N = k + 1
	O = *(*int32)(unsafe.Add(b, uint32(o)))
	if N < O {
		k = N
		s = s + 8
		H = O
		goto q
	}
	goto i
y:
	if A == 0 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bK
	aR = Fn10003(m, a+416)
	b = m.M
	if aR == 0 {
		goto b
	}
	goto l
A:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(Q)
	goto B
z:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ci
	Fn9072(m, a+3200, a+80)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, Z, h, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, i, j, at, au, k, l int32
	var d, av, e, f, n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, g int32
	var aG, aH, aI, aJ int32
	var c, o, aK, aL, aM, aN, aO, p, aP, aQ, aR, aS, aT, aU, q, aV int64
	var aW, aX, aY, aZ, r, s, a0, a1, t, a2, a3, a4, a5, a6, u, v int64
	var a7, a8, w, a9, ba, bb, bc, bd, x, y, be, bf, z, bg, bh, bi int64
	var bj, bk, A, B, bl, bm, bn, bo, bp, bq, br, bs, C, bt, bu, bv int64
	var bw, bx, D, E, by, bz, F, bA, bB, bC, bD, bE, G, bF, bG, bH int64
	var bI, bJ, bK, bL, H, bM, bN, bO, I, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, J, cl, cm, cn, K, co, cp int64
	var L, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, N, cA, cB, cC, cD, cE, cF, cG, O, P, Q, R, S, cH, T float64
	var U, cI float64
	V = m.G0
	b = V - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+1088)) < 131073 {
		goto d
	}
	Fn8678(m, b+1088)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4631952216750555136
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = o
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aK != o {
		goto s
	}
	cz = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cz, float64(48)) != 0 {
		goto e
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4633359591634108416
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = q
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aV != q {
		goto u
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cA, float64(58)) != 0 {
		goto f
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4634274385308418048
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = t
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a2 != t {
		goto w
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cB, float64(65)) != 0 {
		goto g
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4636033603912859648
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = w
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a9 != w {
		goto y
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cC, float64(90)) != 0 {
		goto h
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4636526185122103296
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = z
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bg != z {
		goto A
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cD, float64(97)) != 0 {
		goto i
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4638285403726544896
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = C
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bt != C {
		goto C
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cE, float64(122)) != 0 {
		goto j
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4679239875398991872
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = F
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bA != F {
		goto E
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cF, float64(65535)) != 0 {
		goto k
	}
F:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	g = aF + l1
	cH = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cH
	J = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = J
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn4012(m, b+1040, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(K+-1) {
		goto G
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 0 {
		goto H
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	Fn10004(m, l0, b+176, b+160)
	a = m.M
b:
	m.G0 = b + 3152
	return
a:
	return
e:
	N = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p != 1 {
		goto I
	}
	h = base.F64_eq(N, float64(36))
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(h)
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto J
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
s:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	Y = Fn10149(m, b+832, b+816)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto t
	}
	goto e
I:
	if base.I32_wrap_i64(p) != 1 {
		h = 0
		goto m
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(N) == 36)
	goto m
J:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto K
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
u:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	ab = Fn10149(m, b+800, b+784)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto v
	}
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto L
	}
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	ae = Fn10149(m, b+768, b+752)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto x
	}
	goto g
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto M
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	Fn10004(m, l0, b+704, b+688)
	a = m.M
	goto b
y:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bd
	ah = Fn10149(m, b+736, b+720)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto z
	}
	goto h
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
i:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	B = 4636385447633747968
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	am = Fn10154(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_s(am)
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto N
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
A:
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	ak = Fn10149(m, b+672, b+656)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto B
	}
	goto i
N:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto O
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	Fn10004(m, l0, b+608, b+592)
	a = m.M
	goto b
C:
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	ao = Fn10149(m, b+640, b+624)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if 0 < ao {
		goto D
	}
	goto j
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4640185359819341824
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = G
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bF != G {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	cG = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.F64_ge(cG, float64(170))
	if i != 0 {
		goto Q
	}
	O = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = O
	if i != 0 {
		goto n
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto S
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	Fn10004(m, l0, b+288, b+272)
	a = m.M
	goto b
E:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	ar = Fn10149(m, b+576, b+560)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		goto F
	}
	goto k
n:
	au = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	Q = *(*float64)(unsafe.Add(a, uint32(l)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Q
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = base.I64_extend_i32_u(d)
	if d == au {
		goto p
	}
	if d != 7 {
		goto T
	}
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto p
	}
T:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	e = Fn10049(m, av, 72)
	a = m.M
	f = k + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	Fn10109(m, e, n, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(e)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	Fn9495(m, b+1024, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d != 9 {
		goto U
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	Fn8778(m, b+848, b+416)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(I+-1) {
		goto V
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+848))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto q
	}
r:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	Fn8800(m, b+992, b+320, b+304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
W:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
X:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ce
	goto o
P:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bJ
	j = Fn10149(m, b+544, b+528)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	if uint32(j) < 2 {
		goto Y
	}
	P = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = P
	if 1 < uint32(j) {
		goto o
	}
	goto n
Q:
	O = float64(1)
	goto R
Y:
	P = float64(1)
	goto Z
p:
	Fn10017(m, 42, 97192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	Fn10157(m, b+960, b+480, 97168, 6191376)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	Fn9870(m, b+1008, b+464, b+448, b+432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto X
q:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	Fn10157(m, b+976, b+384, 97168, 2693256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	Fn9870(m, b+992, b+368, b+352, b+336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto W
V:
	if I == 0 {
		goto r
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	ax = Fn10003(m, b+400)
	a = m.M
	if ax == 0 {
		goto r
	}
	goto q
S:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto b
c:
	L = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	cI = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cI
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn4012(m, b+1040, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto l
G:
	if K == 0 {
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	aH = Fn10003(m, b+224)
	a = m.M
	if aH != 0 {
		goto l
	}
	goto c
H:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto b
}
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, Z, h, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, i, j, at, au, k, l int32
	var d, av, e, f, n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, g int32
	var aG, aH, aI, aJ int32
	var c, o, aK, aL, aM, aN, aO, p, aP, aQ, aR, aS, aT, aU, q, aV int64
	var aW, aX, aY, aZ, r, s, a0, a1, t, a2, a3, a4, a5, a6, u, v int64
	var a7, a8, w, a9, ba, bb, bc, bd, x, y, be, bf, z, bg, bh, bi int64
	var bj, bk, A, B, bl, bm, bn, bo, bp, bq, br, bs, C, bt, bu, bv int64
	var bw, bx, D, E, by, bz, F, bA, bB, bC, bD, bE, G, bF, bG, bH int64
	var bI, bJ, bK, bL, H, bM, bN, bO, I, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, J, cl, cm, cn, K, co, cp int64
	var L, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, N, cA, cB, cC, cD, cE, cF, cG, O, P, Q, R, S, cH, T float64
	var U, cI float64
	V = m.G0
	b = V - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+1088)) < 131073 {
		goto d
	}
	Fn8678(m, b+1088)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4631952216750555136
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = o
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aK != o {
		goto s
	}
	cz = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cz, float64(48)) != 0 {
		goto e
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4633359591634108416
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = q
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aV != q {
		goto u
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cA, float64(58)) != 0 {
		goto f
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4634274385308418048
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = t
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a2 != t {
		goto w
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cB, float64(65)) != 0 {
		goto g
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4636033603912859648
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = w
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a9 != w {
		goto y
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cC, float64(90)) != 0 {
		goto h
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4636526185122103296
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = z
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bg != z {
		goto A
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cD, float64(97)) != 0 {
		goto i
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4638285403726544896
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = C
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bt != C {
		goto C
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cE, float64(122)) != 0 {
		goto j
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4679239875398991872
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = F
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bA != F {
		goto E
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cF, float64(65535)) != 0 {
		goto k
	}
F:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	g = aF + l1
	cH = *(*float64)(unsafe.Add(a, uint32(g)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cH
	J = int64(*(*uint8)(unsafe.Add(a, uint32(g)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = J
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn4273(m, b+1040, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(K+-1) {
		goto G
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 0 {
		goto H
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	Fn10004(m, l0, b+176, b+160)
	a = m.M
b:
	m.G0 = b + 3152
	return
a:
	return
e:
	N = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p != 1 {
		goto I
	}
	h = base.F64_eq(N, float64(36))
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(h)
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto J
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
s:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	Y = Fn10149(m, b+832, b+816)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto t
	}
	goto e
I:
	if base.I32_wrap_i64(p) != 1 {
		h = 0
		goto m
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(N) == 36)
	goto m
J:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto K
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
u:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	ab = Fn10149(m, b+800, b+784)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto v
	}
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto L
	}
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	ae = Fn10149(m, b+768, b+752)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto x
	}
	goto g
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto M
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	Fn10004(m, l0, b+704, b+688)
	a = m.M
	goto b
y:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bd
	ah = Fn10149(m, b+736, b+720)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto z
	}
	goto h
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
i:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	B = 4636385447633747968
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	am = Fn10154(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_s(am)
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto N
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
A:
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	ak = Fn10149(m, b+672, b+656)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto B
	}
	goto i
N:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto O
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	Fn10004(m, l0, b+608, b+592)
	a = m.M
	goto b
C:
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	ao = Fn10149(m, b+640, b+624)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if 0 < ao {
		goto D
	}
	goto j
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4640185359819341824
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = G
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bF != G {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	cG = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.F64_ge(cG, float64(170))
	if i != 0 {
		goto Q
	}
	O = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = O
	if i != 0 {
		goto n
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto S
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	Fn10004(m, l0, b+288, b+272)
	a = m.M
	goto b
E:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	ar = Fn10149(m, b+576, b+560)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		goto F
	}
	goto k
n:
	au = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	Q = *(*float64)(unsafe.Add(a, uint32(l)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Q
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = base.I64_extend_i32_u(d)
	if d == au {
		goto p
	}
	if d != 7 {
		goto T
	}
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto p
	}
T:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	e = Fn10049(m, av, 72)
	a = m.M
	f = k + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	Fn10109(m, e, n, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(e)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	Fn9495(m, b+1024, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d != 9 {
		goto U
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	Fn8778(m, b+848, b+416)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(I+-1) {
		goto V
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+848))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto q
	}
r:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	Fn8800(m, b+992, b+320, b+304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
W:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
X:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ce
	goto o
P:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bJ
	j = Fn10149(m, b+544, b+528)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	if uint32(j) < 2 {
		goto Y
	}
	P = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = P
	if 1 < uint32(j) {
		goto o
	}
	goto n
Q:
	O = float64(1)
	goto R
Y:
	P = float64(1)
	goto Z
p:
	Fn10017(m, 42, 97192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	Fn10157(m, b+960, b+480, 97168, 6199584)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	Fn9870(m, b+1008, b+464, b+448, b+432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto X
q:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	Fn10157(m, b+976, b+384, 97168, 3048360)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	Fn9870(m, b+992, b+368, b+352, b+336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto W
V:
	if I == 0 {
		goto r
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	ax = Fn10003(m, b+400)
	a = m.M
	if ax == 0 {
		goto r
	}
	goto q
S:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto b
c:
	L = int64(*(*uint8)(unsafe.Add(a, uint32(g)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	cI = *(*float64)(unsafe.Add(a, uint32(g)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cI
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn4273(m, b+1040, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto l
G:
	if K == 0 {
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	aH = Fn10003(m, b+224)
	a = m.M
	if aH != 0 {
		goto l
	}
	goto c
H:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto b
}
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, b, av, aw, l, h, ax, ay, az, E, aA, F, aB, aC, aD, r int32
	var G, H, I, J, aE, K, L, d, N, s, aF, aG, aH, O, aI, aJ int32
	var aK, aL, t, P, Q, e, R, u, aM, aN, aO, S, aP, aQ, aR, aS int32
	var aT, T, aU, U, aV, aW, aX, aY, aZ, a0, a1, V, a2, a3, a4, W int32
	var o int32
	var c, a5, a6, a7, a8, a9, ba, v, bb, X, bc, bd, be, bf, bg, bh int64
	var bi, bj, Y, Z, bk, bl, aa, bm, bn, bo, bp, bq, br, bs, bt, ab int64
	var f, bu, bv, bw, bx, w, by, bz, bA, bB, bC, bD, x, bE, bF, bG int64
	var bH, bI, bJ, ac, ad, bK, ae, bL, bM, bN, bO, bP, i, g, bQ, y int64
	var af, bR, bS, p, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, z, ag, ca, cb, cc, cd, ce, cf, cg, ch, q int64
	var ah, ai, ci, aj, cj, ck, ak, al, am, cl, cm, cn, co, cp, cq, cr int64
	var cs, an, ao, ap, ct, cu, cv, cw, cx, cy, cz, cA int64
	var aq, cB, cC, cD, cE, j, ar, A, as, cF, cG, n, cH, k, cI, cJ float64
	var at, cK, B, cL, cM, C, D, cN, cO, cP float64
	au = m.G0
	b = au - 2880
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+800)) < 131073 {
		goto j
	}
	Fn8678(m, b+800)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aq = base.F64_convert_i32_u(l1)
c:
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a5 != 1 {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if a6 != 1 {
		goto k
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l4)))
	cC = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_le(cB, cC) != 0 {
		goto l
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aq
	a2 = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+512)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(h)+504)) = 0
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(an) != 4 {
		goto A
	}
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	Fn9070(m, b+2864, 1, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cw
	o = b + 768
m:
	cz = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	m.G0 = b + 2880
	return
a:
	return
l:
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bb
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(X) == 4 {
		goto n
	}
	if v&4294967295 == 4 {
		goto n
	}
	if X == 1 {
		E = l5
		goto B
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	Fn9067(m, b+2864, b+576)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = b + 2864
B:
	cD = *(*float64)(unsafe.Add(a, uint32(E)))
	if v == 1 {
		F = l4
		goto C
	}
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bf
	Fn9067(m, b+2848, b+560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = b + 2848
C:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	cE = *(*float64)(unsafe.Add(a, uint32(F)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_sub(cD, cE)
	r = b + 752
o:
	j = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	I = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(H >> (uint(I) % 32))
	J = I
F:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if bp != 1 {
		goto p
	}
	if J == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	cF = *(*float64)(unsafe.Add(a, uint32(b)+768))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(cF, cG)
G:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K != 72 {
		goto H
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if ab != 1 {
		x = ab
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto q
	}
	d = base.I32_trunc_sat_f64_u(n)
I:
	if 2147483646 < uint32(d) {
		goto r
	}
	if base.F64_ne(n, base.F64_convert_i32_u(d)) != 0 {
		goto r
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = base.I32_trunc_sat_f64_u(cH)
	s = l + N
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aF) <= uint32(d) {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aG) <= uint32(d) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+aH+d<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bK
	if base.I32_wrap_i64(ad) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(N)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	Fn9424(m, b+2864, b+336, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bN
K:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
	i = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aq
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+432)))
	k = *(*float64)(unsafe.Add(a, uint32(h)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(t) & 255
	P = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if P != 72 {
		goto L
	}
	if t&255 != 1 {
		goto h
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto s
	}
	e = base.I32_trunc_sat_f64_u(k)
M:
	if 2147483646 < uint32(e) {
		goto t
	}
	if base.F64_ne(k, base.F64_convert_i32_u(e)) != 0 {
		goto t
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+768))
	R = base.I32_trunc_sat_f64_u(cI)
	u = l + R
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aM) <= uint32(e) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aN) <= uint32(e) {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(l+aO+e<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto N
	}
	p = 1
	B = base.F64_reinterpret_i64(g)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = B
	z = p
O:
	if base.I32_wrap_i64(z) == 4 {
		goto v
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ag&4294967295 == 4 {
		goto v
	}
	if z == 1 {
		T = b + 720
		goto P
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	Fn9067(m, b+2864, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	T = b + 2864
P:
	cL = *(*float64)(unsafe.Add(a, uint32(T)))
	if ag == 1 {
		U = l3
		goto Q
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	Fn9067(m, b+2848, b+192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	U = b + 2848
Q:
	cM = *(*float64)(unsafe.Add(a, uint32(U)))
	D = base.F64_sub(cL, cM)
R:
	if base.F64_eq(D, float64(0)) != 0 {
		goto w
	}
	if base.F64_lt(D, float64(0)) != 0 {
		goto x
	}
S:
	if base.I32_wrap_i64(i) != 4 {
		goto T
	}
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = am
	cl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9070(m, b+2864, 1, b+96, b+80)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = co
U:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cs
	goto c
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	ax = Fn10149(m, b+608, b+592)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 < ax {
		goto z
	}
	goto l
n:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	Fn9070(m, b+752, 1, b+544, b+528)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if base.I32_wrap_i64(Y) != 4 {
		goto V
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bl
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	Fn9070(m, b+736, 10, b+496, b+480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	J = base.B2i32(bm == 1)
	goto F
V:
	if Y == 1 {
		r = b + 752
		goto o
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	Fn9067(m, b+2864, b+512)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = b + 2864
	goto o
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		G = 0
		goto W
	}
	ar = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ar)), j)
	if base.F64_lt(A, float64(0)) != 0 {
		goto X
	}
	as = A
Y:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
W:
	H = G
	goto E
X:
	as = base.F64_add(A, ar)
	goto Y
p:
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	Fn9558(m, b+784, b+464, b+448)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto G
e:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ac
	goto f
d:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bH
	Fn9878(m, b+2864, b+400, b+384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	i = x
	goto g
H:
	w = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if K&-129 != 67 {
		x = w
		goto d
	}
	if w != 1 {
		x = w
		goto d
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bB
	Fn9060(m, b+2864, b+432, b+416)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bD
	i = 1
	goto g
q:
	if base.F64_gt(n, float64(0)) != 0 {
		goto Z
	}
	L = 0
aa:
	d = L
	goto I
Z:
	L = -1
	goto aa
r:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	Fn9878(m, b+768, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = 1
	goto g
J:
	if f&4398046511104 != 0 {
		O = b + 2864
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	z = b9
	goto O
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	Fn9878(m, b+2864, b+288, b+272)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b8
	goto i
L:
	if P&-129 != 67 {
		goto h
	}
	if t&255 != 1 {
		goto h
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b0
	Fn9060(m, b+2864, b+320, b+304)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b2
	goto i
s:
	if base.F64_gt(k, float64(0)) != 0 {
		goto ab
	}
	Q = 0
ac:
	e = Q
	goto M
ab:
	Q = -1
	goto ac
t:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	Fn9878(m, b+720, b+256, b+240)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto i
b:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(R)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	bR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	Fn9424(m, b+2864, b+224, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	p = bS
	B = cK
	goto u
N:
	if g&4398046511104 == 0 {
		goto ad
	}
	S = b + 2864
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	y = bQ
	at = cJ
ae:
	if base.I32_wrap_i64(y) != 0 {
		p = y
		B = at
		goto u
	}
	goto b
ad:
	y = int64(uint64(g)>>43) & 255
	at = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto ae
x:
	if i != 1 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	cN = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(cN, float64(1))
	goto c
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ah
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	aX = Fn10149(m, b+144, b+128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != -1 {
		goto S
	}
	goto x
w:
	aW = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+512)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(h)+504)) = 4607182418800017408
	o = b + 784
	goto m
ag:
	if base.I32_wrap_i64(q) != 1 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto y
	}
	goto w
v:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	Fn9070(m, b+2864, 1, b+176, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if q != 1 {
		goto ag
	}
	D = C
	goto R
af:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn9558(m, l4, b+64, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
T:
	if i == 1 {
		V = b + 784
		goto ah
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cq
	Fn9067(m, b+2864, b+112)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	V = b + 2864
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	cO = *(*float64)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(cO, float64(-1))
	goto U
A:
	if an == 1 {
		W = l4
		goto ai
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	Fn9067(m, b+2864, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	W = b + 2864
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	cP = *(*float64)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(cP, float64(-1))
	o = b + 768
	goto m
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aG, b, aH, aI, G, c, e, aJ, f, u, aK, H, I, J, aL, aM int32
	var aN, aO, aP, aQ, K, aR, aS, aT, aU, aV, aW, L, g, aX, h, v int32
	var aY, N, O, P, aZ, a0, Q, i, a1, j, w, a2, R, S, T, a3 int32
	var a4, a5, a6, U, k, a7, l, x, a8, V, W, X, a9, ba, Y, n int32
	var bb, o, y, bc, Z, aa, ab, bd, be, ac, p, bf, q, z, bg, ad int32
	var ae, af, bh, bi, ag, r, bj, s, A, bk, ah, ai, aj, bl, bm, bn int32
	var bo int32
	var d, bp, bq, br, bs, bt, bu, ak, al, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, t, bM, bN, bO, bP, am int64
	var bQ, bR, bS, bT, bU, bV, B, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var C, D, an, ao, b5, b6, b7, b8, b9, ca, cb, cc, ap, aq, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, ar, as, cr, cs int64
	var ct, cu, cv, cw, cx, cy, E, F, at, au, cz, cA, cB, cC, cD, cE int64
	var av, aw, cF, cG, cH, cI, cJ, cK, cL, cM, ax, ay, cN, cO, az, aA int64
	var cP, cQ, cR, cS, cT, cU, aB int64
	var cV, cW, cX, aC, aD, aE, aF, cY, cZ, c0, c1, c2, c3, c4, c5, c6 float64
	var c7, c8, c9 float64
	aG = m.G0
	b = aG - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+848)) < 131073 {
		goto e
	}
	Fn8678(m, b+848)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bq
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = *(*float64)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if br == 7 {
		goto n
	}
	e = G
o:
	if e == 0 {
		f = G
		goto p
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aJ
p:
	if f == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[65])))
	if int32(uint32(u)>>16) != f {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + aK
	I = u & 65535
	J = I << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	cW = *(*float64)(unsafe.Add(a, uint32(H+J+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cW
q:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	Fn10157(m, b+784, b+624, 127160, 3799032)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	Fn9870(m, b+720, b+608, b+592, b+576)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	Fn10157(m, b+832, b+560, 127160, 3799104)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bG
	Fn10157(m, b+816, b+544, 97528, 3799176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	aQ = Fn10129(m, b+528, 102208, 10)
	a = m.M
	if aQ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	K = c + l1
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(K)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bJ
	cX = *(*float64)(unsafe.Add(a, uint32(K)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cX
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	Fn10157(m, b+768, b+512, 127160, 3799248)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	bM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	Fn9870(m, b+704, b+496, b+480, b+464)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(am+-1) {
		goto r
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto b
	}
c:
	U = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cn == 7 {
		goto s
	}
	k = U
t:
	if k == 0 {
		l = U
		goto u
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a7
u:
	if l == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[66])))
	if int32(uint32(x)>>16) != l {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	V = c + a8
	W = x & 65535
	X = W << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
	c3 = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c3
v:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	Fn9881(m, b+720, b+208, b+192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cu
	Y = 0
	c4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cv == 7 {
		goto w
	}
	n = Y
x:
	if n == 0 {
		o = Y
		goto y
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bb
y:
	if o == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[67])))
	if int32(uint32(y)>>16) != o {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + bc
	aa = y & 65535
	ab = aa << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	c5 = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c5
z:
	E = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	at = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn9870(m, b+720, b+160, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cB == 7 {
		goto A
	}
	p = ac
B:
	if p == 0 {
		q = ac
		goto C
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bf
C:
	if q == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[68])))
	if int32(uint32(z)>>16) != q {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ad = c + bg
	ae = z & 65535
	af = ae << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cC
	c7 = *(*float64)(unsafe.Add(a, uint32(ad+af+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c7
D:
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	Fn9881(m, b+720, b+96, b+80)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cI
	ag = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cJ == 7 {
		goto E
	}
	r = ag
F:
	if r == 0 {
		s = ag
		goto G
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bj
G:
	if s == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[69])))
	if int32(uint32(A)>>16) != s {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ah = c + bk
	ai = A & 65535
	aj = ai << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cK
	c9 = *(*float64)(unsafe.Add(a, uint32(ah+aj+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c9
H:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ax
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	Fn10157(m, b+720, b+48, 131176, 3800040)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aA
	cP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	Fn9870(m, b+720, b+32, b+16, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo == 0 {
		goto I
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
J:
	m.G0 = b + 2896
	return
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(cV)
	goto o
f:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	Fn9162(m, b+720, b+640, 443768, 3798960)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto q
b:
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	Fn10157(m, b+800, b+432, 127160, 3799320)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	Fn10157(m, b+720, b+416, 128088, 3799392)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	bW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bW
	if 1 < uint64(B+-1) {
		goto K
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto k
	}
d:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b8
	Q = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b9 == 7 {
		goto L
	}
	i = Q
M:
	if i == 0 {
		j = Q
		goto N
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a1
N:
	if j == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[70])))
	if int32(uint32(w)>>16) != j {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	R = c + a2
	S = w & 65535
	T = S << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	c1 = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c1
O:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	Fn10157(m, b+752, b+304, 127160, 3799608)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	Fn10157(m, b+736, b+288, 127912, 3799680)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	Fn9870(m, b+720, b+272, b+256, b+240)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
r:
	if am == 0 {
		goto c
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	aT = Fn10003(m, b+448)
	a = m.M
	if aT == 0 {
		goto c
	}
	goto b
k:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
	L = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l3)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b1 == 7 {
		goto P
	}
	g = L
Q:
	if g == 0 {
		h = L
		goto R
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aX
R:
	if h == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[71])))
	if int32(uint32(v)>>16) != h {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	N = c + aY
	O = v & 65535
	P = O << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b2
	cZ = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cZ
S:
	C = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	an = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	Fn9870(m, b+720, b+368, b+352, b+336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
K:
	if B == 0 {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	aW = Fn10003(m, b+400)
	a = m.M
	if aW == 0 {
		goto d
	}
	goto k
P:
	g = base.I32_trunc_sat_f64_u(cY)
	goto Q
m:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	Fn9162(m, b+720, b+384, 444056, 3799464)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto S
L:
	i = base.I32_trunc_sat_f64_u(c0)
	goto M
l:
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	Fn9162(m, b+720, b+320, 443768, 3799536)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto O
s:
	k = base.I32_trunc_sat_f64_u(c2)
	goto t
g:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	Fn9162(m, b+720, b+224, 444040, 3799752)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto v
w:
	n = base.I32_trunc_sat_f64_u(c4)
	goto x
h:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	Fn9162(m, b+720, b+176, 444056, 3799824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto z
A:
	p = base.I32_trunc_sat_f64_u(c6)
	goto B
i:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	Fn9162(m, b+720, b+112, 444040, 3799896)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto D
E:
	r = base.I32_trunc_sat_f64_u(c8)
	goto F
j:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn9162(m, b+720, b+64, 443768, 3799968)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto H
I:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto J
}
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, f, e, an, ao, ap, aq, r, s, ar, as, t int32
	var at, au, av, aw, ax, ay, az, aA, aB, d, aC, u, aD, v, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, w, p, aM, aN, aO, aP, aQ, aR, aS, k int32
	var l, x, aT, aU, aV int32
	var c, aW, aX, y, z, aY, aZ, A, a0, a1, B, a2, C, D, E, a3 int64
	var F, a4, n, a5, a6, a7, a8, o, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, G, H, g, I, bn, J, K, h, L, bo int64
	var N, O, i, P, Q, R, j, S, bp, bq, q, br, T, bs, bt, bu int64
	var U, V, W, bv, bw, bx, X, Y, Z, aa, by, bz, bA, bB, ab, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, ac, bM, bN, bO, bP, bQ, ad int64
	var bR, bS, bT, bU, bV, ae, bW, bX, bY, bZ, b0, b1, b2, af, b3, b4 int64
	var b5, b6, b7, ag, b8, b9, ca, cb, cc int64
	var cd, ce, ah, ai, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq float64
	var cr, cs, ct float64
	aj = m.G0
	b = aj - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+1536)) < 131073 {
		goto d
	}
	Fn8678(m, b+1536)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aX
	Fn10157(m, b+1504, b+928, 3152, 4291080)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = cd
	y = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	ce = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = z
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aZ
	Fn9900(m, l0, b+912, b+896)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(A+-1) {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l0)))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto c
	}
f:
	cq = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cq
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bT
	Fn9900(m, b+1488, b+864, b+848)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if aO != 72 {
		goto g
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aP = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cr))+12))
	if aP == 0 {
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bV
	Fn10157(m, b+1232, b+768, 111680, 4291584)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cs
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b0
	Fn9870(m, b+1456, b+752, b+736, b+720)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	m.G0 = b + 3584
	return
a:
	return
c:
	cf = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cf
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	Fn10157(m, b+1488, b+656, 268120, 4291152)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	Fn10157(m, b+1456, b+640, 433736, 4291224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = f + r
	cg = *(*float64)(unsafe.Add(a, uint32(s)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(r)
	E = int64(*(*uint8)(unsafe.Add(a, uint32(s)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = E
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	Fn10157(m, b+1408, b+624, 472832, 4291296)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	t = f + as
	ch = *(*float64)(unsafe.Add(a, uint32(t)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ch
	F = int64(*(*uint8)(unsafe.Add(a, uint32(t)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	Fn10157(m, b+1376, b+608, 472848, 4291368)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	Fn9870(m, b+1360, b+592, b+576, b+560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	Fn9876(m, b+1344, b+544, b+528, b+512, b+496)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn9870(m, b+1328, b+480, b+464, b+448)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	Fn10157(m, b+1312, b+432, 368, 4291440)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = G
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = H
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	Fn9121(m, b+1232, b+416, b+400, b+384)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	J = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = K
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	Fn8869(m, b+1296, b+368, b+352, b+336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	Fn9121(m, b+1232, b+320, b+304, b+288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = j
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	Fn8869(m, b+1232, b+272, b+256, b+240)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	Fn9120(m, b+1280, 11)
	a = m.M
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	d = f + base.I32_trunc_sat_f64_u(cm)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4688588473014157312
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ci
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cj
	aC = 1987
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(aC)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bo)
	cn = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cn
	br = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	u = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = ck
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = cl
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = q
	aD = 9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aD)
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	if v != 0 {
		goto i
	}
	aE = Fn10115(m, 473608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aE)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	Fn9394(m, b+1232, b+224, 2290560, b+208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
j:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	aI = Fn10113(m, aH+3942, aG)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aI)
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = U
	V = 4691881647778299904
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = V
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	Fn9217(m, b+1232, b+192, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = 4691151572057456640
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Z
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	by = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn9432(m, b+1232, b+144, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	co = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = co
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	Fn9901(m, b+1232, b+96, b+80, b+64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bH
	cp = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cp
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bJ
	w = 0
	p = Fn10106(m, w, 2)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	Fn10109(m, p, w, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(p)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	Fn9901(m, b+1232, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
e:
	if A == 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a1
	ao = Fn10003(m, b+880)
	a = m.M
	if ao != 0 {
		goto f
	}
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(v)
	goto j
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	Fn10157(m, b+1232, b+832, 111680, 6242712)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ct
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ag
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cc
	Fn9870(m, b+1472, b+816, b+800, b+784)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
h:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	k = Fn10049(m, aS, 72)
	a = m.M
	l = f + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b2
	Fn10109(m, k, x, b+704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(k)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b5
	Fn9301(m, b+1456, b+688, b+672)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, o, N, O, P, Q, R, p, q, S, T, U, V int32
	var W, X, Y, r, s, Z, aa, ab, t, ac, ad, ae, af, u, v, ag int32
	var ah, ai, aj, ak, al, am, an, w, x, ao, ap, aq, ar, as, at, y int32
	var z, au, av, aw, i, ax, ay, az, j, aA, aB, aC, k, aD, aE, aF int32
	var l, aG, aH, aI, n, aJ, aK, aL, aM, aN int32
	var c, aO, aP, A, aQ, aR, B, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, C, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, e, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, f, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, g, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, h, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var D, E, F, G, cY, H, I, cZ, c0, c1, c2, c3 float64
	_, _, _, _, _ = ay, aB, aE, aH, aK
	J = m.G0
	b = J - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+1232)) < 131073 {
		goto e
	}
	Fn8678(m, b+1232)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch o + -11 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if o == 72 {
		goto n
	}
	if o != 81 {
		goto o
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aP
	Fn8778(m, b+1088, b+1072)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(A+-1) {
		goto p
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
g:
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cV
	Fn9503(m, b+1184, b+880, b+864, b+848)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
q:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
b:
	m.G0 = b + 3312
	return
a:
	return
h:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto b
c:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cN
	Fn8950(m, b+1216, b+192, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto h
i:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	goto b
d:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cF
	Fn8893(m, b+1216, b+432, b+416, b+400)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto i
r:
	aI = m.G0
	n = aI - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(n))) = 33554836
	aJ = *(*int32)(unsafe.Add(a, _consts[47]))
	aK = Fn9991(m, aJ, 33554854, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aF = m.G0
	l = aF - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(l))) = 33554836
	aG = *(*int32)(unsafe.Add(a, _consts[47]))
	aH = Fn9991(m, aG, 33554854, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aC = m.G0
	k = aC - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(k))) = 33554836
	aD = *(*int32)(unsafe.Add(a, _consts[47]))
	aE = Fn9991(m, aD, 33554854, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	az = m.G0
	j = az - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(j))) = 33554836
	aA = *(*int32)(unsafe.Add(a, _consts[47]))
	aB = Fn9991(m, aA, 33554854, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aw = m.G0
	i = aw - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	ax = *(*int32)(unsafe.Add(a, _consts[47]))
	ay = Fn9991(m, ax, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	Fn10157(m, b+1168, b+144, 1236544, 6359576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if ar == 6 {
		goto w
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	Fn9875(m, b+1120, b+128, b+112, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto b
f:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b1
	Fn10157(m, b+1152, b+1040, 1236544, 6359504)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if al == 6 {
		goto x
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b9
	Fn9875(m, b+1120, b+1024, b+1008, b+992, b+976)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
y:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ch
	goto q
p:
	if A == 0 {
		goto g
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bZ
	aj = Fn10003(m, b+1056)
	a = m.M
	if aj == 0 {
		goto g
	}
	goto f
n:
	ab = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(c0))+12))
	if ac == ab {
		goto z
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	Fn10157(m, b+1200, b+832, 1236544, 6353888)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if ae == 6 {
		goto A
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bH
	Fn9875(m, b+1120, b+816, b+800, b+784, b+768)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
B:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bP
C:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto b
m:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bd
	Fn8778(m, b+1104, b+624)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(C+-1) {
		goto D
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto k
	}
	goto d
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	Fn8778(m, b+1136, b+384)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(B+-1) {
		goto E
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto c
	}
F:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	Fn10157(m, b+1200, b+352, 1236544, 6353744)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if P == 6 {
		goto G
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	Fn9875(m, b+1120, b+336, b+320, b+304, b+288)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
H:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bb
	goto h
E:
	if B == 0 {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	N = Fn10003(m, b+368)
	a = m.M
	if N == 0 {
		goto c
	}
	goto F
G:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	p = base.I32_trunc_sat_f64_u(cY)
	q = *(*int32)(unsafe.Add(a, uint32(R+p)))
	if 10033 <= uint32(q) {
		goto v
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	S = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[73])))
	m.T0[S].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(p)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto H
k:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bh
	Fn10157(m, b+1200, b+592, 1236544, 6353816)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if W == 6 {
		goto I
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	Fn9875(m, b+1120, b+576, b+560, b+544, b+528)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
J:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bx
	goto i
D:
	if C == 0 {
		goto d
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bf
	U = Fn10003(m, b+608)
	a = m.M
	if U == 0 {
		goto d
	}
	goto k
I:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	r = base.I32_trunc_sat_f64_u(cZ)
	s = *(*int32)(unsafe.Add(a, uint32(Y+r)))
	if 10033 <= uint32(s) {
		goto u
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[73])))
	m.T0[Z].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(r)|8589934592, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto J
z:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bV
	Fn9190(m, b+1216, b+672, b+656, b+640)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
A:
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	u = base.I32_trunc_sat_f64_u(c1)
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if 10033 <= uint32(v) {
		goto t
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[73])))
	m.T0[ag].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(u)|8589934592, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto B
x:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	w = base.I32_trunc_sat_f64_u(c2)
	x = *(*int32)(unsafe.Add(a, uint32(an+w)))
	if 10033 <= uint32(x) {
		goto s
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = g
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[73])))
	m.T0[ao].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(w)|8589934592, b+960, b+944, b+928, b+912, b+896)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto y
w:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	y = base.I32_trunc_sat_f64_u(c3)
	z = *(*int32)(unsafe.Add(a, uint32(at+y)))
	if 10033 <= uint32(z) {
		goto r
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = h
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	au = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[73])))
	m.T0[au].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(y)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
	goto j
}
