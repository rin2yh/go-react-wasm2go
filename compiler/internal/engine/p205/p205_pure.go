package p205

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p204"
	"math"
	"unsafe"
)

func Fn195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, b, aO, aP, z, c, f, aQ, g, t, aR, A, B, C, aS, aT int32
	var D, h, aU, i, u, aV, E, F, G, aW, H, j, aX, k, v, aY int32
	var I, J, K, aZ, a0, L, l, a1, n, w, a2, N, O, P, a3, Q int32
	var a4, a5, a6, R, a7, a8, a9, ba, bb, bc, bd, be, bf, S, o, bg int32
	var p, x, bh, T, U, V, bi, bj, bk, W, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, e int32
	var d, bv, bw, bx, by, y, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, X, Y, bM, bN, bO, bP, q, bQ, Z, aa, ab, ac, bR int64
	var bS, bT, bU, r, bV, bW, bX, bY, bZ, b0, b1, b2, ad, b3, b4, ae int64
	var af, ag, ah, b5, b6, b7, b8, ai, aj, ak, al, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, s, cj, ck, cl, cm, cn, co, am, an, ao, ap int64
	var aq, ar, cp, cq, as, cr, cs, at, ct, cu, cv, cw, au, cx, cy, av int64
	var aw, ax, ay, az, aA, cz, cA, aB, aC, aD, aE, cB, cC, cD, cE, cF int64
	var cG, aF, cH, cI, aG, cJ, cK, cL, cM int64
	var cN, cO, aH, aI, cP, cQ, cR, cS, cT, cU, cV, cW, aJ, aK, cX, cY float64
	var cZ, aL, aM float64
	aN = m.G0
	b = aN - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aO-(b+1040)) < 131073 {
		goto f
	}
	Fn8678(m, b+1040)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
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
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bv == 7 {
		goto s
	}
	f = z
t:
	if f == 0 {
		g = z
		goto u
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aQ
u:
	if g == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(t)>>16) != g {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + aR
	B = t & 65535
	C = B << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bw
	cO = *(*float64)(unsafe.Add(a, uint32(A+C+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cO
v:
	y = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = y
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bz
	if 1 < uint64(y+-1) {
		goto w
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto h
	}
i:
	H = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto x
	}
	j = H
y:
	if j == 0 {
		k = H
		goto z
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aX
z:
	if k == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[3])))
	if int32(uint32(v)>>16) != k {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aY
	J = v & 65535
	K = J << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bJ
	cS = *(*float64)(unsafe.Add(a, uint32(I+K+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cS
A:
	X = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Fn8719(m, b+864, b+640)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_eq(cT, float64(0)) != 0 {
		goto B
	}
	L = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bM == 7 {
		goto C
	}
	l = L
D:
	if l == 0 {
		n = L
		goto E
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a1
E:
	if n == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[4])))
	if int32(uint32(w)>>16) != n {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + a2
	O = w & 65535
	P = O << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	cV = *(*float64)(unsafe.Add(a, uint32(N+P+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cV
F:
	q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bQ
	if q == 0 {
		goto l
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	Q = base.I32_trunc_sat_f64_u(cW)
	if q != 7 {
		goto G
	}
	if Q == 0 {
		goto l
	}
G:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = Fn10113(m, a5+5289, a4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(a6)
	R = base.I32_wrap_i64(q)
	if R == 81 {
		goto H
	}
	if R != 72 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	if a7 == 0 {
		goto J
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	Fn10157(m, b+928, b+448, 97256, 5477640)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	Fn9870(m, b+960, b+432, b+416, b+400)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
K:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b0
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if W == 81 {
		goto L
	}
	if W != 72 {
		goto M
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bl = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cZ))+12))
	if bl == 0 {
		goto N
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	Fn10157(m, b+912, b+144, 97264, 5477784)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ao = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	cp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	Fn9870(m, b+944, b+128, b+112, b+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
O:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	e = b + 960
b:
	cL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 3088
	return
a:
	return
s:
	f = base.I32_trunc_sat_f64_u(cN)
	goto t
g:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = by
	Fn9162(m, b+864, b+704, 720872, 5477352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto v
h:
	D = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC == 7 {
		goto P
	}
	h = D
Q:
	if h == 0 {
		i = D
		goto R
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aU
R:
	if i == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[6])))
	if int32(uint32(u)>>16) != i {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + aV
	F = u & 65535
	G = F << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	cQ = *(*float64)(unsafe.Add(a, uint32(E+G+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cQ
S:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bH
	e = b + 1008
	goto b
w:
	if y == 0 {
		goto i
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	aT = Fn10003(m, b+688)
	a = m.M
	if aT == 0 {
		goto i
	}
	goto h
P:
	h = base.I32_trunc_sat_f64_u(cP)
	goto Q
n:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	Fn9162(m, b+864, b+672, 720872, 5477424)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto S
x:
	j = base.I32_trunc_sat_f64_u(cR)
	goto y
j:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	Fn9162(m, b+864, b+656, 243488, 5477496)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto A
o:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = co
	goto m
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	Fn9106(m, b+960, b+496, b+480, b+464)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto o
l:
	Fn10017(m, 42, 97192)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	S = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto T
	}
	o = S
U:
	if o == 0 {
		p = S
		goto V
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bg
V:
	if p == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[7])))
	if int32(uint32(x)>>16) != p {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	T = c + bh
	U = x & 65535
	V = U << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ce
	cY = *(*float64)(unsafe.Add(a, uint32(T+V+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cY
W:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ci
	e = b + 1024
	goto b
C:
	l = base.I32_trunc_sat_f64_u(cU)
	goto D
k:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	Fn9162(m, b+864, b+608, 243488, 5477568)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto F
I:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	Fn10157(m, b+896, b+336, 97256, 6290664)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	Fn9870(m, b+976, b+320, b+304, b+288)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto m
H:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b2
	Fn8778(m, b+832, b+592)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(ad+-1) {
		goto X
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto q
	}
	goto c
J:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = r
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	Fn8733(m, b+960, b+384, b+368, b+352)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto K
q:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	Fn10157(m, b+928, b+560, 97256, 5477712)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	Fn9870(m, b+960, b+544, b+528, b+512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto o
X:
	if ad == 0 {
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	bb = Fn10003(m, b+576)
	a = m.M
	if bb == 0 {
		goto c
	}
	goto q
T:
	o = base.I32_trunc_sat_f64_u(cX)
	goto U
p:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cg
	Fn9162(m, b+864, b+624, 368, 5477928)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto W
r:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cK
	e = b + 960
	goto b
d:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cI
	aG = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn9179(m, b+944, b+176, b+160)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto r
M:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+880, b+48, 97264, 6290736)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aD = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	cB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	Fn9870(m, b+864, b+32, b+16, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cG
	e = b + 960
	goto b
L:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cw
	Fn8778(m, b+768, b+272)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(au+-1) {
		goto Y
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto e
	}
	goto d
N:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = as
	cr = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	at = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn9192(m, b+944, b+80, b+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto O
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	Fn10157(m, b+912, b+240, 97264, 5477856)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ax = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	cz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn9870(m, b+944, b+224, b+208, b+192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto r
Y:
	if au == 0 {
		goto d
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cy
	bp = Fn10003(m, b+256)
	a = m.M
	if bp == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aW, b, aX, aY, H, c, n, aZ, o, u, a0, I, J, K, a1, a2 int32
	var a3, a4, a5, L, v, N, w, O, e, P, a6, a7, Q, a8, x, a9 int32
	var ba, bb, R, bc, bd, k, be, bf, p, y, bg, S, T, U, bh, bi int32
	var V, bj, z, bk, W, q, bl, r, A, bm, X, Y, Z, bn, bo, bp int32
	var bq, br, bs, aa, bt, B, C, ab, D, E, ac, f, ad, bu, bv, ae int32
	var bw, bx, by, bz, af, ag, bA, bB, bC, s, l, bD, t, F, bE, ah int32
	var ai, aj, bF, bG int32
	var d, bH, bI, bJ, bK, bL, bM, ak, al, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, am, an, bX, ao, bY, bZ, b0, b1, b2, g, b3, b4, b5 int64
	var b6, h, ap, aq, b7, b8, ar, as, b9, at, ca, au, av, cb, cc, cd int64
	var ce, cf, aw, ax, cg, ch, ay, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, az, aA, cv, cw, cx, cy, cz, cA, aB, aC, G, aD int64
	var aE, aF, cB, cC, aG, aH, cD, i, cE, cF, j, aI, aJ, cG, cH, cI int64
	var cJ, cK, aK, aL, cL, aM, cM, cN, cO, cP, cQ, cR, cS, cT, aN, aO int64
	var cU, cV, aP int64
	var cW, cX, cY, cZ, c0, aQ, aR, c1, aS, aT, c2, c3, c4, c5, c6, c7 float64
	var aU, aV, c8 float64
	aW = m.G0
	b = aW - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aX-(b+736)) < 131073 {
		goto p
	}
	Fn8678(m, b+736)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
p:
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
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bI
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 7 {
		goto w
	}
	n = H
x:
	if n == 0 {
		o = H
		goto y
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aZ
y:
	if o == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(u)>>16) != o {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	I = c + a0
	J = u & 65535
	K = J << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bK
	cX = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cX
z:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bS
	Fn9876(m, b+2784, b+512, b+496, b+480, b+464)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	Fn10157(m, b+720, b+448, 268120, 6161424)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	Fn10157(m, b+704, b+432, 319032, 6161496)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	bX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bX
	ao = an & 4294967295
	if ao == 72 {
		goto A
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	Fn9115(m, b+672, b+416)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	Fn10116(m, b+400)
	a = m.M
A:
	cY = *(*float64)(unsafe.Add(a, uint32(b)+688))
	L = base.I32_trunc_sat_f64_u(cY)
	v = c + L
	N = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto B
	}
	w = N
C:
	O = c + w
	e = N
b:
	if ao != 72 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P <= e {
		goto c
	}
	if uint32(P) <= uint32(e) {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a6) <= uint32(e) {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+a7+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = g
e:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = as
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b9
	if base.I32_wrap_i64(as) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(L)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	ca = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	Fn9424(m, b+640, b+352, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
F:
	k = e + 1
f:
	au = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	Fn10157(m, b+2784, b+336, 183536, 6161784)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cc
	if w != 0 {
		goto G
	}
	p = 0
H:
	if p == 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+6161856+p<<2&28)))
	if int32(uint32(y)>>16) != p {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	S = c + bg
	T = y & 65535
	U = T << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cd
	c1 = *(*float64)(unsafe.Add(a, uint32(S+U+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c1
I:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	cg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn994(m, b+2784, b+304, b+288)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(ay+-1) {
		goto J
	}
	V = 1
	aS = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != V {
		e = k
		goto b
	}
	z = V
s:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if ck != 0 {
		goto K
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(c2) == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cm
	Fn9116(m, b+2784, b+256)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
L:
	if z != 0 {
		goto g
	}
	W = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn == 7 {
		goto M
	}
	q = W
N:
	if q == 0 {
		r = W
		goto O
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bl
O:
	if r == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[9])))
	if int32(uint32(A)>>16) != r {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	X = c + bm
	Y = A & 65535
	Z = Y << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = co
	c4 = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c4
P:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cu
	Fn10157(m, b+2784, b+224, 268120, 6162000)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn10157(m, b+688, b+208, 111736, 6162072)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	Fn9887(m, b+2784, b+192, b+176)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	Fn10157(m, b+2784, b+160, 268120, 6162144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn10157(m, b+2784, b+144, 663576, 6162216)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	aa = 0
	aF = G & 4294967295
	if aF == 72 {
		B = aa
		goto Q
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	Fn9115(m, b+2784, b+128)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	Fn10116(m, b+112)
	a = m.M
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	B = base.I32_trunc_sat_f64_u(c5)
Q:
	C = c + B
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ab = base.I32_trunc_sat_f64_u(c6)
	D = c + ab
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto R
	}
	E = 0
S:
	ac = c + E
	f = aa
T:
	if aF != 72 {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if ad <= f {
		goto h
	}
	if uint32(ad) <= uint32(f) {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bu) <= uint32(f) {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bv+f<<3)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = i
j:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aL
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cL
	if base.I32_wrap_i64(aL) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ab)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	cM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cM
	Fn9424(m, b+2784, b+48, f)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cO
W:
	s = f + 1
	l = b + 640
k:
	cP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cQ
	if E != 0 {
		goto X
	}
	t = 0
Y:
	if t == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+6162288+t<<2&28)))
	if int32(uint32(F)>>16) != t {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ah = c + bE
	ai = F & 65535
	aj = ai << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cR
	c8 = *(*float64)(unsafe.Add(a, uint32(ah+aj+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c8
v:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	cU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	Fn9887(m, b+2784, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG == 0 {
		f = s
		goto T
	}
a:
	return
w:
	n = base.I32_trunc_sat_f64_u(cW)
	goto x
q:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bM
	Fn9162(m, b+2784, b+528, 872176, 6161352)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto z
B:
	w = base.I32_trunc_sat_f64_u(cZ)
	goto C
c:
	z = 0
	goto s
Z:
	z = 1
	goto s
d:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ar
	goto e
D:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	Fn9207(m, b+2784, b+384)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b6
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	x = c + base.I32_trunc_sat_f64_u(c0)
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a9) < 3 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(ba) <= 2 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bb)+16))
	if h == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(h) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
m:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aq+-1) {
		goto ab
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto c
	}
	k = e
	goto f
E:
	if g&4398046511104 != 0 {
		Q = b + 2784
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
l:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ap
	goto m
aa:
	if h&4398046511104 != 0 {
		R = b + 576
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto m
ab:
	if aq == 0 {
		k = e
		goto f
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	bc = Fn10003(m, b+368)
	a = m.M
	if bc != 0 {
		goto c
	}
	k = e
	goto f
G:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	p = bf
	goto H
r:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	Fn9162(m, b+2784, b+320, 455248, 6161856)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto I
J:
	if ay == 0 {
		e = k
		goto b
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	bj = Fn10003(m, b+272)
	a = m.M
	if bj == 0 {
		e = k
		goto b
	}
	goto Z
g:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	m.G0 = b + 2800
	return
M:
	q = base.I32_trunc_sat_f64_u(c3)
	goto N
t:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cq
	Fn9162(m, b+2784, b+240, 455248, 6161928)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto P
R:
	E = base.I32_trunc_sat_f64_u(c7)
	goto S
i:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aK
	goto j
h:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if cI != 0 {
		goto ac
	}
	if B == 0 {
		goto g
	}
ac:
	Fn10117(m)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	Fn9116(m, b+2784, b+64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto g
U:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cF
	Fn9207(m, b+608, b+96)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bx) < 3 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(by) <= 2 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+bz)+16))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
o:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(aJ+-1) {
		goto ae
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		s = f
		l = b + 608
		goto k
	}
	goto h
V:
	if i&4398046511104 != 0 {
		ae = b + 2784
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
n:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	goto o
ad:
	if j&4398046511104 != 0 {
		af = b + 544
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
ae:
	ag = b + 608
	if aJ == 0 {
		s = f
		l = ag
		goto k
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	bA = Fn10003(m, b+80)
	a = m.M
	if bA == 0 {
		s = f
		l = ag
		goto k
	}
	goto h
X:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	t = bD
	goto Y
u:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	Fn9162(m, b+2784, b+32, 455248, 6162288)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn1353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aX, a, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var t, bc, bd, be, u, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, v, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var l, w, x, y, z, A, B, bF, bG, C, D, n, f, bH, bI, bJ int32
	var bK, e, E, bL, g, h, F, G, H, bM int32
	var c, I, J, bN, bO, i, K, L, bP, bQ, bR, bS, N, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, O, b1, b2, P, Q, R, b3, b4, S, b5, b6 int64
	var b7, o, b8, T, b9, ca, U, p, V, W, X, Y, cb, cc, cd, ce int64
	var j, cf, cg, ch, ci, cj, ck, cl, cm, Z, cn, co, aa, ab, ac, ad int64
	var cp, cq, cr, cs, ae, af, ag, ah, ct, cu, cv, cw, k, cx, cy, cz int64
	var cA, cB, cC, ai, aj, ak, al, am, an, cD, cE, ao, cF, cG, ap, cH int64
	var cI, cJ, cK, aq, cL, cM, ar, as, at, au, av, aw, cN, cO, ax, ay int64
	var az, aA, cP, cQ, cR, cS, cT, cU, aB, cV, cW, aC, cX, cY, cZ, c0 int64
	var aD, c1, c2, aE, aF, aG, aH, c3, c4, c5, c6, c7, c8 int64
	var aI, aJ, c9, aK, aL, aM, da, aN, aO, db, aP, aQ, d, aR, q, aS float64
	var aT, r, aU, aV, s, aW float64
	aX = m.G0
	a = aX - 3456
	m.G0 = a
	if 33030144 <= uint32(a+1408) {
		goto g
	}
	aY = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aY-(a+1408)) < 131073 {
		goto g
	}
	Fn8678(m, a+1408)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = I
	J = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = J
	bN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = J
	Fn9904(m, a+1376, a+912, a+896)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	K = 4689171214176878592
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = i
	L = 4693252738778136576
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i
	Fn9329(m, a+1360, a+880, a+864)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bS
	Fn9906(m, a+1392, a+848, a+832)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(N+-1) {
		goto p
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto b
	}
q:
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = O
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = b2
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = O
	Fn9878(m, a+1344, a+800, a+784)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = R
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = b4
	Fn9878(m, a+1120, a+768, a+752)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = S
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = b5
	if base.I32_wrap_i64(S) != 72 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	a8 = *(*int32)(unsafe.Add(b, _consts[0]))
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	a9 = *(*int32)(unsafe.Add(b, uint32(a8+base.I32_trunc_sat_f64_u(c9))))
	aK = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = aK
	aM = aK
s:
	if base.F64_eq(aM, float64(3)) != 0 {
		goto h
	}
c:
	aD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aD
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c2
	aE = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aD
	d = Fn9549(m, a+80, a+64)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
	z = l
	A = l
	B = l
u:
	bF = *(*int32)(unsafe.Add(b, _consts[0]))
	bG = 3
	C = int32(*(*uint8)(unsafe.Add(b, _consts[10])))
	D = int32(*(*uint16)(unsafe.Add(b, uint32(C<<1)+uint32(_consts[11]))))
	n = C * 12
	f = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[12])))
	bH = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[13])))
	if uint32(bH) <= uint32(f) {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[12]))) = f + D
	bI = *(*int32)(unsafe.Add(b, _consts[14]))
	bJ = 72
	*(*uint8)(unsafe.Add(b, uint32(bI+int32(uint32(f)>>4)))) = uint8(bJ)
	e = f
w:
	E = 0
	bL = *(*int32)(unsafe.Add(b, _consts[0]))
	g = bL + e
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = bG
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(b, uint32(g))) = E
	h = bF + e
	F = B & 255
	if F != 0 {
		goto x
	}
	aF = -2243003720663040
y:
	*(*int64)(unsafe.Add(b, uint32(h)+32)) = aF
	G = int32(uint32(z)>>8) & 255
	if G != 0 {
		goto z
	}
	aG = -2243003720663040
A:
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = aG
	H = int32(uint32(A)>>16) & 255
	if H != 0 {
		goto B
	}
	aH = -2243003720663040
C:
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = aH
	*(*int32)(unsafe.Add(b, uint32(h))) = 3
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(e)
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 72
	bM = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bM == 0 {
		goto D
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c6
	Fn10004(m, l0, a+48, a+32)
	b = m.M
d:
	m.G0 = a + 3456
	return
a:
	return
b:
	a4 = Fn10115(m, 582752)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(a4)
	a5 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if a5 == 0 {
		goto E
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bY
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto d
p:
	if N == 0 {
		goto b
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bU
	a3 = Fn10003(m, a+816)
	b = m.M
	if a3 != 0 {
		goto q
	}
	goto b
E:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b0
	goto d
h:
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = T
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ca
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = T
	Fn9888(m, a+1328, a+720, a+704)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if p == 0 {
		goto i
	}
	da = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	t = base.I32_trunc_sat_f64_u(da)
	if p != 7 {
		goto F
	}
	if t == 0 {
		goto i
	}
F:
	bc = 0
	bd = *(*int32)(unsafe.Add(b, _consts[5]))
	be = Fn10113(m, bd+5009, bc)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(be)
	u = base.I32_wrap_i64(p)
	if u == 81 {
		goto G
	}
	if u != 72 {
		goto H
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(b, _consts[0]))
	bh = *(*int32)(unsafe.Add(b, uint32(bg+t)+12))
	if bh == bf {
		goto I
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = V
	Fn10157(m, a+1248, a+544, 97256, 4495992)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = X
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ce
	Fn9870(m, a+1280, a+528, a+512, a+496)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
J:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ck
j:
	v = *(*int32)(unsafe.Add(b, uint32(a)+1304))
	if v == 81 {
		goto K
	}
	if v != 72 {
		goto L
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(b, _consts[0]))
	db = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	bu = *(*int32)(unsafe.Add(b, uint32(bt+base.I32_trunc_sat_f64_u(db))+12))
	if bu == bs {
		goto M
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ai
	Fn10157(m, a+1232, a+240, 97264, 4496136)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = am
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cE
	Fn9870(m, a+1264, a+224, a+208, a+192)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
N:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cI
k:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c0
	goto c
O:
	if base.I32_wrap_i64(o) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aL) != 3 {
		goto c
	}
	goto h
r:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = b7
	Fn9872(m, a+1120, a+736)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = o
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = b8
	aL = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	if o != 1 {
		goto O
	}
	aM = aL
	goto s
l:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cC
	goto j
e:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = k
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = k
	Fn9106(m, a+1280, a+592, a+576, a+560)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto l
i:
	Fn10017(m, 42, 97192)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ae
	Fn10157(m, a+1216, a+432, 97256, 6256752)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ag
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cw
	Fn9870(m, a+1296, a+416, a+400, a+384)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto j
G:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cm
	Fn8778(m, a+1056, a+688)
	b = m.M
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if 1 < uint64(Z+-1) {
		goto P
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto m
	}
	goto e
I:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = j
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	Fn8733(m, a+1280, a+480, a+464, a+448)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto J
m:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aa
	Fn10157(m, a+1248, a+656, 97256, 4496064)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ac
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cs
	Fn9870(m, a+1280, a+640, a+624, a+608)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto l
P:
	if Z == 0 {
		goto e
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = co
	bl = Fn10003(m, a+672)
	b = m.M
	if bl == 0 {
		goto e
	}
	goto m
n:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cY
	goto k
f:
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aB
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cW
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aB
	Fn9179(m, a+1264, a+272, a+256)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto n
L:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ax
	Fn10157(m, a+1200, a+144, 97264, 6256824)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cS
	Fn9870(m, a+1120, a+128, a+112, a+96)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cU
	goto k
K:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cK
	Fn8778(m, a+992, a+368)
	b = m.M
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if 1 < uint64(aq+-1) {
		goto Q
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto o
	}
	goto f
M:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ao
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cG
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ao
	Fn9192(m, a+1264, a+176, a+160)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto N
o:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ar
	Fn10157(m, a+1232, a+336, 97264, 4496208)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = av
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cO
	Fn9870(m, a+1264, a+320, a+304, a+288)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto n
Q:
	if aq == 0 {
		goto f
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cM
	by = Fn10003(m, a+352)
	b = m.M
	if by == 0 {
		goto f
	}
	goto o
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		w = 0
		goto R
	}
	aR = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aR)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto S
	}
	aS = q
T:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aS))
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		x = 0
		goto U
	}
	aT = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aT)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto V
	}
	aU = r
W:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		y = 0
		goto X
	}
	aV = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aV)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto Y
	}
	aW = s
Z:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
X:
	z = x
	A = w
	B = y
	goto u
S:
	aS = base.F64_add(q, aR)
	goto T
V:
	aU = base.F64_add(r, aT)
	goto W
Y:
	aW = base.F64_add(s, aV)
	goto Z
v:
	bK = Fn10019(m, D, 72)
	b = m.M
	e = bK
	goto w
x:
	aF = base.I64_reinterpret_f64(base.F64_convert_i32_u(F))
	goto y
z:
	aG = base.I64_reinterpret_f64(base.F64_convert_i32_u(G))
	goto A
B:
	aH = base.I64_reinterpret_f64(base.F64_convert_i32_u(H))
	goto C
D:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(l0))) = c8
	goto d
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, b, aj, ak, al, k, d, c, e, am, h, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, u, ay, n, az, v, aA, aB, aC, aD, o int32
	var aE, aF, w, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, x, f, aU, aV, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, l, bb, bc, bd, be, t, bf, bg, bh, bi int32
	var g, z, A, B, bj, C, D, bk, bl, bm, p, bn, bo, bp, bq, E int64
	var br, bs, bt, q, bu, bv, bw, bx, F, G, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, H, I, J, bP, bQ int64
	var K, L, N, O, bR, bS, r, bT, bU, P, Q, i, R, s, bV, bW int64
	var S, T, j, U, V, W, X, bX, bY, Y, Z, aa, ab, bZ, b0, b1 int64
	var b2, ac int64
	var b3, b4, b5, b6, ad, b7, ae, af, b8, b9, ag, ca, cb, cc, ah float64
	ai = m.G0
	b = ai - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+896)) < 131073 {
		goto b
	}
	Fn8678(m, b+896)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	al = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, al, 29)
	a = m.M
	c = k + d
	b3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = b3
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	b4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = b4
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	am = Fn10113(m, e+2895, d)
	a = m.M
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = base.F64_convert_i32_u(am)
	Fn10056(m, d)
	a = m.M
	an = Fn10113(m, e+2896, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = base.F64_convert_i32_u(an)
	Fn10056(m, d)
	a = m.M
	ao = Fn10113(m, e+2899, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = base.F64_convert_i32_u(ao)
	Fn10056(m, d)
	a = m.M
	ap = Fn10113(m, e+2900, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = base.F64_convert_i32_u(ap)
	Fn10056(m, d)
	a = m.M
	aq = Fn10113(m, e+2901, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = base.F64_convert_i32_u(aq)
	Fn10056(m, d)
	a = m.M
	ar = Fn10113(m, e+2902, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = base.F64_convert_i32_u(ar)
	Fn10056(m, d)
	a = m.M
	as = Fn10113(m, e+2903, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_u(as)
	Fn10056(m, d)
	a = m.M
	at = Fn10113(m, e+2905, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = base.F64_convert_i32_u(at)
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4680877185651703808
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4680878285163331584
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4680880484186587136
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4680881583698214912
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 4680882683209842688
	Fn10056(m, d)
	a = m.M
	au = Fn9364(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(au)
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	bj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	Fn10157(m, b+752, b+528, 96544, 2258880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	C = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = b5
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	ax = Fn10113(m, e+2871, d)
	a = m.M
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(ax)
	Fn10056(m, d)
	a = m.M
	ay = Fn10113(m, e+2875, d)
	a = m.M
	Fn9120(m, b+848, 2)
	a = m.M
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	n = k + base.I32_trunc_sat_f64_u(b6)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = base.F64_convert_i32_u(ay)
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(az)
	v = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if v != 0 {
		goto f
	}
	aA = Fn10115(m, 439576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aA)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
	Fn9394(m, b+752, b+512, 2259168, b+496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	Fn1951(m, b+864, d, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn10113(m, e+2876, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 6
	ad = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ad
	Fn9120(m, b+752, 2)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bq
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	o = k + base.I32_trunc_sat_f64_u(b7)
	aE = 6
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = ad
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aF)
	w = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if w != 0 {
		goto h
	}
	aG = Fn10115(m, 439640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aG)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	Fn9394(m, b+752, b+448, 2259240, b+432)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	bu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	Fn1951(m, b+832, d, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn9120(m, b+880, 2)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bx
	aJ = Fn10113(m, e+2877, d)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	ae = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ae
	aK = Fn10113(m, e+2878, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	af = base.F64_convert_i32_u(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = af
	aL = Fn10113(m, e+2879, d)
	a = m.M
	aM = Fn10113(m, e+2880, d)
	a = m.M
	aN = Fn10113(m, e+2881, d)
	a = m.M
	aO = Fn10113(m, e+2882, d)
	a = m.M
	aP = Fn10113(m, e+2883, d)
	a = m.M
	aQ = Fn10113(m, e+2884, d)
	a = m.M
	aR = Fn10113(m, e+2885, d)
	a = m.M
	aS = Fn10113(m, e+2886, d)
	a = m.M
	aT = Fn10113(m, e+2887, d)
	a = m.M
	x = 11
	Fn9120(m, b+800, x)
	a = m.M
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f = k + base.I32_trunc_sat_f64_u(b8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 434041037028460038
	aU = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+88)) = uint16(aU)
	aV = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+90)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ae
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(aL)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = base.F64_convert_i32_u(aM)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(aN)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = base.F64_convert_i32_u(aO)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(a, uint32(f)+104)) = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(f)+112)) = base.F64_convert_i32_u(aT)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if y != 0 {
		goto j
	}
	aW = Fn10115(m, 440392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aW)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	by = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	Fn9394(m, b+752, b+384, 2259888, b+368)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	Fn1952(m, b+752, d, b+352, b+336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	Fn1953(m, b+752, d, b+320)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if a0 == 0 {
		goto l
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	Fn9166(m, b+752, b+304, 96504, b+288, 3769440, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	H = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
	if H == 6 {
		J = H
		goto m
	}
	a2 = Fn10113(m, e+2888, 0)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(a2)
	J = I
m:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	Fn10157(m, b+752, b+272, 376, 3769656)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
	N = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	bR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn9136(m, b+752, b+256, b+240, b+224, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if base.I32_wrap_i64(J) != 6 {
		goto n
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ag = b9
o:
	a6 = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = ag
	Fn10056(m, d)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	bT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	Fn9881(m, b+752, b+208, b+192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Fn1954(m, b+752, d, b+176, b+160, b+144)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+752))
	R = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = ca
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn9881(m, b+752, b+128, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn1954(m, b+752, d, b+96, b+80, b+64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+752))
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = cb
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+464)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = -4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = 4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = 4613937818241073152
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4611686018427387904
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 0
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	if V == 6 {
		X = V
		goto r
	}
	bb = Fn10113(m, e+2893, d)
	a = m.M
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bb)
	X = W
r:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	Fn10157(m, b+752, b+48, 376, 3770664)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Z
	aa = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9136(m, b+752, b+32, b+16, b, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if base.I32_wrap_i64(X) != 6 {
		goto s
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ah = cc
t:
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = ah
	Fn10056(m, d)
	a = m.M
	bf = Fn10113(m, e+2897, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = base.F64_convert_i32_u(bf)
	Fn10056(m, d)
	a = m.M
	bg = Fn10113(m, e+2898, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = base.F64_convert_i32_u(bg)
	Fn10056(m, d)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bh == 0 {
		goto u
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
v:
	m.G0 = b + 2944
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(v)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(w)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto k
l:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a5 = Fn10113(m, e+2888, 0)
	a = m.M
	ag = base.F64_convert_i32_u(a5)
	goto o
s:
	be = Fn10113(m, e+2893, d)
	a = m.M
	ah = base.F64_convert_i32_u(be)
	goto t
u:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto v
}
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aE, b, aF, aG, aH, u, c, e, aI, G, aJ, aK, H, f, aL, k int32
	var v, aM, I, J, K, L, aN, N, aO, aP, aQ, O, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, P, g, a4, l, w, a5, Q int32
	var R, S, T, a6, a7, a8, U, h, a9, n, x, ba, V, W, X, Y int32
	var bb, bc, bd, Z, i, be, o, y, bf, aa, ab, ac, ad, bg, ae, p int32
	var bh, q, z, bi, af, ag, ah, bj, bk, ai, j, bl, r, A, bm, aj int32
	var ak, al, am, bn, bo, bp, bq, br, bs int32
	var d, an, bt, bu, bv, B, ao, ap, bw, bx, by, bz, aq, bA, bB, bC int64
	var bD, bE, bF, C, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, s, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, ar, b0, b1, b2, b3, b4, b5 int64
	var as, at, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var t, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, au, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, av, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, aw, cP, cQ, cR, cS, cT, cU, cV, D, cW, cX, cY, E, F int64
	var ax, ay, cZ, c0, c1, c2, c3, c4, c5, az, c6, c7, c8, c9, da, db int64
	var aA, aB, dc, dd, de, df, aC, aD, dg, dh, di, dj, dk, dl, dm, dn float64
	var do, dp float64
	aE = m.G0
	b = aE - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+848)) < 131073 {
		goto d
	}
	Fn8678(m, b+848)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	d = 0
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
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(an+-1) {
		goto u
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 471176)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	u = 7
	Fn9120(m, b+832, u)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+832))
	e = c + base.I32_trunc_sat_f64_u(dc)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(u)
	aI = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(e)+19)) = -1023278397
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4688364172642091008
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = B
	ao = 4691702564821925888
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 4691538737589387264
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if G != 0 {
		goto v
	}
	aJ = Fn10115(m, 470488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aJ)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = by
	Fn9394(m, b+2896, b+624, 2288688, b+608)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
w:
	if bv == 0 {
		goto x
	}
	H = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto y
	}
	f = H
z:
	if f == 0 {
		k = H
		goto A
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	k = aL
A:
	if k == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(v)>>16) != k {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aM = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	I = c + aM
	J = v & 65535
	K = 3
	L = J << (uint(K) % 32)
	de = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(I+L+v&65528)+8)) = de
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < uint32(K) {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bF
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == 0 {
		goto i
	}
	df = *(*float64)(unsafe.Add(a, uint32(l3)))
	N = base.I32_trunc_sat_f64_u(df)
	if C != 7 {
		goto B
	}
	if N == 0 {
		goto i
	}
B:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = Fn10113(m, aP+3880, aO)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aQ)
	O = base.I32_wrap_i64(C)
	if O == 81 {
		goto C
	}
	if O != 72 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	if aR == 0 {
		goto E
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	Fn10157(m, b+752, b+416, 296120, 4248672)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	Fn9870(m, b+784, b+400, b+384, b+368)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
F:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
j:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto G
	}
	P = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto H
	}
	g = P
I:
	if g == 0 {
		l = P
		goto J
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	l = a4
J:
	if l == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[20])))
	if int32(uint32(w)>>16) != l {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+824))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Q = c + a5
	R = w & 65535
	S = 3
	T = R << (uint(S) % 32)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(Q+T+w&65528)+8)) = dh
	*(*uint8)(unsafe.Add(a, uint32(Q+R+T&524224))) = uint8(au)
	if uint32(base.I32_wrap_i64(au)) < uint32(S) {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn10157(m, b+2896, b+208, 268120, 4248888)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cC
	if a7 == 0 {
		goto K
	}
	U = 0
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto L
	}
	h = U
M:
	if h == 0 {
		n = U
		goto N
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	n = a9
N:
	if n == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[21])))
	if int32(uint32(x)>>16) != n {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+840))
	ba = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	V = c + ba
	W = x & 65535
	X = 3
	Y = W << (uint(X) % 32)
	dj = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(V+Y+x&65528)+8)) = dj
	*(*uint8)(unsafe.Add(a, uint32(V+W+Y&524224))) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < uint32(X) {
		goto n
	}
	Fn10056(m, h)
	a = m.M
n:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cJ
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cL
	Fn10157(m, b+2896, b+160, 430896, 4249032)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	if bc == 0 {
		goto O
	}
	Z = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cO == 7 {
		goto P
	}
	i = Z
Q:
	if i == 0 {
		o = Z
		goto R
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	o = be
R:
	if o == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[22])))
	if int32(uint32(y)>>16) != o {
		goto o
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bf = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aa = c + bf
	ab = y & 65535
	ac = 3
	ad = ab << (uint(ac) % 32)
	dl = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(aa+ad+y&65528)+8)) = dl
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ad&524224))) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < uint32(ac) {
		goto p
	}
	Fn10056(m, i)
	a = m.M
p:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cV
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	ae = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	if D == 7 {
		goto S
	}
	p = ae
T:
	if p == 0 {
		q = ae
		goto U
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bh
U:
	if q == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[23])))
	if int32(uint32(z)>>16) != q {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	af = c + bi
	ag = z & 65535
	ah = ag << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cW
	dn = *(*float64)(unsafe.Add(a, uint32(af+ah+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = dn
V:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = F
	ax = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn9933(m, b+768, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if base.I32_wrap_i64(D) == 0 {
		goto W
	}
	ai = 0
	do = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c5 == 7 {
		goto X
	}
	j = ai
Y:
	if j == 0 {
		r = ai
		goto Z
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	r = bl
Z:
	if r == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[24])))
	if int32(uint32(A)>>16) != r {
		goto r
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+776))
	bm = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aj = c + bm
	ak = A & 65535
	al = 3
	am = ak << (uint(al) % 32)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(aj+am+A&65528)+8)) = dp
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+am&524224))) = uint8(az)
	if uint32(base.I32_wrap_i64(az)) < uint32(al) {
		goto b
	}
	Fn10056(m, j)
	a = m.M
b:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	m.G0 = b + 2912
	return
u:
	if an == 0 {
		goto f
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	aH = Fn10003(m, b+640)
	a = m.M
	if aH == 0 {
		goto f
	}
	goto e
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(G)
	goto w
s:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cr
	goto j
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	Fn9626(m, b+2896, b+464, b+448, b+432)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	goto s
i:
	Fn10017(m, 42, 97192)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	f = base.I32_trunc_sat_f64_u(dd)
	goto z
g:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bD
	Fn9166(m, b+2896, b+592, 470312, b+576, 4248528, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto h
D:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cd
	Fn10157(m, b+736, b+304, 296120, 6241632)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	Fn9870(m, b+816, b+288, b+272, b+256)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
C:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bZ
	Fn8778(m, b+688, b+560)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ar+-1) {
		goto aa
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto t
	}
	goto c
E:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	Fn8725(m, b+2896, b+352, b+336, b+320)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bV
	goto F
t:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b5
	Fn10157(m, b+2896, b+528, 296120, 4248744)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b6
	Fn9870(m, b+2896, b+512, b+496, b+480)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cb
	goto s
aa:
	if ar == 0 {
		goto c
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	aV = Fn10003(m, b+544)
	a = m.M
	if aV == 0 {
		goto c
	}
	goto t
W:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	g = base.I32_trunc_sat_f64_u(dg)
	goto I
k:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	Fn9166(m, b+2896, b+240, 470560, b+224, 4248816, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto l
L:
	h = base.I32_trunc_sat_f64_u(di)
	goto M
m:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	Fn9166(m, b+2896, b+192, 470576, b+176, 4248960, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto n
P:
	i = base.I32_trunc_sat_f64_u(dk)
	goto Q
o:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cS
	Fn9166(m, b+2896, b+144, 469824, b+128, 4249104, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto p
S:
	p = base.I32_trunc_sat_f64_u(dm)
	goto T
q:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	Fn9162(m, b+2896, b+112, 470600, 4249176)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto V
X:
	j = base.I32_trunc_sat_f64_u(do)
	goto Y
r:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	Fn9166(m, b+2896, b+16, 470312, b, 4249248, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ad, a, ae, af, d, e, f, n, o, p, q, ag, ah, ai, aj, r int32
	var s, t, ak, al, am, an, u, k, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, v, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, w int32
	var x, aK, aL, aM, aN, y, z, A, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var c, B, C, g, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, D, E, F, G, bh, bi, bj int64
	var bk, h, bl, bm, bn, bo, H, bp, bq, br, I, J, bs, bt, bu, bv int64
	var bw, bx, i, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, K, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, L, co, N, O, P, Q, cp, cq int64
	var cr, cs, R, S, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, T, U int64
	var V, cD, cE, cF, W, X, cG, cH, cI, cJ, j, cK, cL, cM, cN, Y int64
	var cO, cP, cQ, l, Z, aa, ab, cR, ac float64
	ad = m.G0
	a = ad - 3520
	m.G0 = a
	if 33030144 <= uint32(a+1472) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ae-(a+1472)) < 131073 {
		goto c
	}
	Fn8678(m, a+1472)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	e = Fn10114(m, l1, 2)
	b = m.M
	f = d + e
	cO = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = cO
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+32)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto i
	}
	Fn10056(m, e)
	b = m.M
i:
	cP = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = cP
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto j
	}
	Fn10056(m, e)
	b = m.M
j:
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = g
	aW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aW
	if g == 0 {
		goto d
	}
	cQ = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	n = base.I32_trunc_sat_f64_u(cQ)
	if g != 7 {
		goto k
	}
	if n == 0 {
		goto d
	}
k:
	o = 0
	p = Fn10106(m, o, 2)
	b = m.M
	q = d + p
	*(*int32)(unsafe.Add(b, uint32(q))) = o
	aX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aY
	Fn10157(m, a+1440, a+1008, 268120, 6142488)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = a0
	Fn10157(m, a+1424, a+992, 143416, 6142560)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 72
	l = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = l
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = a2
	Fn9921(m, a+1200, a+976)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = a6
	Fn9212(m, a+1184, a+960, a+944)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = 0
	s = Fn10106(m, r, 2)
	b = m.M
	t = d + s
	*(*int32)(unsafe.Add(b, uint32(t))) = r
	a7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = a8
	Fn10157(m, a+1408, a+928, 268120, 6142632)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ba
	Fn10157(m, a+1392, a+912, 625464, 6142704)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 72
	Z = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = Z
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bc
	Fn9920(m, a+1152, a+896)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bg
	Fn9212(m, a+1184, a+880, a+864)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = Z
	u = 0
	k = *(*int32)(unsafe.Add(b, _consts[5]))
	ao = Fn10113(m, k+8310, u)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(ao)
	ap = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if ap == u {
		goto l
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = D
	Fn10157(m, a+1312, a+848, 97256, 6142848)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = F
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bk
	Fn9870(m, a+1344, a+832, a+816, a+800)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
m:
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = l
	H = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = H
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = br
	Fn9212(m, a+1184, a+736, a+720)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = l
	au = Fn10113(m, k+8311, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(au)
	av = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if av == 0 {
		goto n
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = I
	Fn10157(m, a+1264, a+704, 97256, 6142992)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bx
	Fn9870(m, a+1296, a+688, a+672, a+656)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
o:
	v = base.I32_wrap_i64(g)
	if v == 81 {
		goto p
	}
	if v != 72 {
		goto q
	}
	az = *(*int32)(unsafe.Add(b, uint32(d+n)+12))
	if az == 0 {
		goto r
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bD
	Fn10157(m, a+1248, a+464, 97264, 6143064)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bJ
	Fn9870(m, a+1184, a+448, a+432, a+416)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bL
s:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bT
e:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 37
	w = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(w)
	x = d + w
	L = int64(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[25]))))
	cR = *(*float64)(unsafe.Add(b, uint32(x)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = L
	co = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = co
	Fn10157(m, a+1184, a+304, 376, 6143208)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = N
	Fn8763(m, a+1072, a+288)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = P
	Q = 4695739009446445056
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = P
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cs
	Fn9218(m, a+1184, a+272, a+256, a+240)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	ct = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cy
	Fn9876(m, a+1184, a+224, a+208, a+192, a+176)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	y = 0
	z = Fn10106(m, y, 2)
	b = m.M
	A = d + z
	*(*int32)(unsafe.Add(b, uint32(A))) = y
	cz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cA
	Fn10157(m, a+1456, a+160, 268120, 6143280)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cC
	Fn10157(m, a+1184, a+144, 319032, 6143352)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ac = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = ac
	T = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = U
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cD
	Fn9212(m, a+1184, a+128, a+112)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = ac
	aR = Fn10113(m, k+8312, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(aR)
	aS = *(*int32)(unsafe.Add(b, uint32(A)+12))
	if aS == 0 {
		goto t
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cF
	Fn10157(m, a+1360, a+96, 167048, 6144792)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cJ
	Fn9870(m, a+1184, a+80, a+64, a+48)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(b, uint32(l0))) = Y
	m.G0 = a + 3520
	return
a:
	return
g:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cn
	goto e
b:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cj
	Fn9179(m, a+1184, a+496, a+480)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cl
	goto g
d:
	Fn10017(m, 42, 97192)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = h
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = h
	Fn8733(m, a+1344, a+784, a+768, a+752)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
n:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = i
	by = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = i
	Fn8733(m, a+1296, a+640, a+624, a+608)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto o
q:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b9
	Fn10157(m, a+1232, a+368, 97264, 6326088)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cf
	Fn9870(m, a+1280, a+352, a+336, a+320)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto e
p:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bV
	Fn8778(m, a+1088, a+592)
	b = m.M
	K = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if 1 < uint64(K+-1) {
		goto u
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto h
	}
	goto b
r:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bP
	Fn9192(m, a+1184, a+400, a+384)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bR
	goto s
h:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bZ
	Fn10157(m, a+1248, a+560, 97264, 6143136)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b5
	Fn9870(m, a+1184, a+544, a+528, a+512)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b7
	goto g
u:
	if K == 0 {
		goto b
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bX
	aD = Fn10003(m, a+576)
	b = m.M
	if aD == 0 {
		goto b
	}
	goto h
t:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = j
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cN
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	Fn9190(m, a+1184, a+32, a+16, a)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var af, b, ag, ah, h, f, c, ai, aj, l, n, ak, al, am, o, an int32
	var p, g, q, r, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, s, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, t, aQ, u, e, aR, v, aS, aT, aU, aV, aW int32
	var d, w, x, aX, aY, y, aZ, a0, z, A, B, a1, a2, a3, a4, a5 int64
	var C, a6, a7, a8, a9, j, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, D, E, bl, bm, bn, bo, F, G, i, bp, bq, br, bs, bt, H int64
	var I, J, bu, bv, bw, bx, by, bz, bA, K, bB, bC, bD, bE, L, N int64
	var O, bF, bG, bH, k, bI, bJ, bK, bL, bM, P, Q, R, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, S, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, T, U, V, W, X, Y, cc, cd, ce int64
	var Z, cf, aa, ab, cg, ac, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, ad, cN, cO, cP, ae float64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY float64
	af = m.G0
	b = af - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+1040)) < 131073 {
		goto b
	}
	Fn8678(m, b+1040)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 8)
	a = m.M
	c = h + f
	cC = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cC
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	cD = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cD
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aY
	Fn10157(m, b+1024, b+768, 594824, 5235648)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	y = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cE
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a0
	Fn10157(m, b+896, b+752, 621792, 5235720)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = A
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = h + l
	cF = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cF
	B = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a1
	Fn2992(m, b+976, l, b+736, b+720)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a3
	Fn10157(m, b+960, b+704, 593160, 5235792)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	o = h + am
	cG = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[28]))))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	p = 5
	Fn9120(m, b+944, p)
	a = m.M
	cI = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = h + base.I32_trunc_sat_f64_u(cI)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681760093488807936
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cJ
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4693897258750443520
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = cH
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = cG
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if r != 0 {
		goto i
	}
	ao = Fn10115(m, 685456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ao)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	Fn9394(m, b+896, b+688, 2443272, b+672)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	j = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a9
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	Fn10157(m, b+896, b+656, 597888, 5235864)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = be
	cL = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cL
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	Fn10157(m, b+976, b+640, 597904, 5235936)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	Fn9881(m, b+896, b+624, b+608)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = E
	bl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bn
	Fn9870(m, b+928, b+592, b+576, b+560)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = cM
	F = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto l
	}
	Fn10056(m, f)
	a = m.M
l:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(au)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = G
	i = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if i == G {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l7)))
	if i != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto c
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = ad
	if 2 < uint32(base.I32_wrap_i64(i)) {
		goto d
	}
e:
	bB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	Fn10157(m, b+896, b+464, 597888, 5236152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cP
	L = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	O = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	bF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bG
	Fn9870(m, b+896, b+448, b+432, b+416)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+896))
	k = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = ae
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto n
	}
	Fn10056(m, f)
	a = m.M
n:
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	Fn10056(m, f)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bL
	Fn10157(m, b+896, b+400, 214544, 5236224)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bM
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cQ
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = Fn10113(m, s+8246, f)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aD)
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	R = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	bN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	bR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	Fn9876(m, b+896, b+384, b+368, b+352, b+336)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	bT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	Fn10157(m, b+896, b+320, 598576, 5237232)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ae
	bX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bX
	cS = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cS
	aG = Fn10113(m, s+8248, f)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aG)
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	Fn9876(m, b+896, b+304, b+288, b+272, b+256)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	Fn10157(m, b+896, b+240, 599336, 5237664)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b9
	cT = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cT
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	Fn10157(m, b+896, b+224, 430584, 5237736)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = U
	V = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn9940(m, b+896, b+208, b+192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Fn10157(m, b+896, b+176, 128088, 5237808)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	cU = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+904))
	Fn10157(m, b+896, b+160, 111736, 5237880)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	cf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cf
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	cV = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn3499(m, b+896, aN, b+144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	t = h + aP
	cX = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))))
	u = 6
	Fn9120(m, b+912, u)
	a = m.M
	cY = *(*float64)(unsafe.Add(a, uint32(b)+912))
	e = h + base.I32_trunc_sat_f64_u(cY)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cg)
	aR = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cU
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683538553546735616
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cR
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cV
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cW
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = cX
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if v != 0 {
		goto o
	}
	aS = Fn10115(m, 686352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aS)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ch = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	Fn9394(m, b+896, b+128, 2444496, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
p:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cr
	Fn9876(m, b+896, b+96, b+80, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	Fn10157(m, b+896, b+32, 183536, 2444568)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cv
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW == 0 {
		goto q
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	Fn10004(m, l0, b+16, b)
	a = m.M
r:
	m.G0 = b + 3088
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto j
d:
	Fn10056(m, f)
	a = m.M
	goto e
c:
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	Fn10157(m, b+896, b+544, 214544, 5236008)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bt
	cN = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cN
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = Fn10113(m, aw+8245, f)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ax)
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	J = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = J
	bu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	by = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bw
	Fn9876(m, b+896, b+528, b+512, b+496, b+480)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bA
	cO = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = cO
	K = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto e
	}
	goto d
o:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	goto p
q:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	goto r
}
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aR, b, aS, aT, R, r, s, aU, t, A, aV, S, T, U, aW, aX int32
	var B, aY, V, aZ, a0, a1, a2, W, a3, X, c, u, a4, v, C, a5 int32
	var Y, Z, aa, a6, a7, a8, ab, w, a9, x, D, ba, ac, ad, ae, bb int32
	var bc, bd, af, y, ag, n, E, ah, be, bf, ai, bg, F, aj, ak, f int32
	var G, bh, bi, bj, al, bk, bl, bm, bn, am, an, g, ao, H, bo, bp int32
	var bq, ap, br, bs, bt, bu, aq, I, bv, bw, ar, as int32
	var d, bx, by, bz, bA, bB, at, au, bC, bD, av, bE, bF, bG, bH, bI int64
	var J, aw, z, ax, ay, bJ, bK, bL, bM, az, aA, bN, bO, bP, bQ, bR int64
	var bS, aB, aC, bT, bU, aD, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var K, L, b5, b6, b7, b8, aE, b9, ca, cb, cc, cd, ce, aF, aG, cf int64
	var cg, ch, ci, cj, ck, h, aH, aI, cl, aJ, cm, cn, co, o, cp, N int64
	var O, i, cq, P, aK, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, j, k, cF, Q, aL, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, p, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, aM, aN, c7, c8, c9, aO, e, da, db, aP, dc float64
	var l, dd, de, aQ, df, q float64
	aR = m.G0
	b = aR - 2912
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aS-(b+832)) < 131073 {
		goto p
	}
	Fn8678(m, b+832)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx&4294967167 != 67 {
		goto A
	}
	R = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if by == 7 {
		goto B
	}
	s = R
C:
	if s == 0 {
		t = R
		goto D
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+6)))
	t = aU
D:
	if t == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+t<<2&28)+uint32(_consts[31])))
	if int32(uint32(A)>>16) != t {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r+s)+12))
	S = r + aV
	T = A & 65535
	U = T << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bz
	c3 = *(*float64)(unsafe.Add(a, uint32(S+U+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = c3
E:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn9886(m, l0, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	m.G0 = b + 2912
	return
a:
	return
A:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = base.I32_wrap_i64(bE)
	if uint32(B+-80) < 12 {
		z = d
		goto j
	}
	if B == 72 {
		z = d
		goto j
	}
	if B == 195 {
		z = d
		goto j
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	Fn9115(m, b+816, b+624)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	Fn10116(m, b+608)
	a = m.M
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	V = base.I32_trunc_sat_f64_u(c4)
	J = *(*int64)(unsafe.Add(a, uint32(b)+824))
	aw = J & 4294967295
	if aw != 0 {
		goto r
	}
	if V != 0 {
		goto r
	}
	z = J
j:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ay
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	Fn9878(m, b+784, b+560, b+544)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bM
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bN
	Fn9878(m, b+2896, b+528, b+512)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bQ
	W = 0
	aD = z
F:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	if aD != 0 {
		goto G
	}
	if W == 0 {
		goto H
	}
G:
	Fn10117(m)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bY
	Fn9116(m, b+2896, b+496)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
H:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b0
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b1 == 7 {
		goto I
	}
	u = X
J:
	if u == 0 {
		v = X
		goto K
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = a4
K:
	if v == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[32])))
	if int32(uint32(C)>>16) != v {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	Y = c + a5
	Z = C & 65535
	aa = Z << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b2
	c6 = *(*float64)(unsafe.Add(a, uint32(Y+aa+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = c6
L:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	Fn9870(m, b+688, b+464, b+448, b+432)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aE+-1) {
		goto M
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto k
	}
N:
	ab = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 7 {
		goto O
	}
	w = ab
P:
	if w == 0 {
		x = ab
		goto Q
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = a9
Q:
	if x == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[33])))
	if int32(uint32(D)>>16) != x {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ac = c + ba
	ad = D & 65535
	ae = ad << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cc
	c8 = *(*float64)(unsafe.Add(a, uint32(ac+ae+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = c8
R:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	Fn9900(m, b+736, b+384, b+368)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ci
	Fn9551(m, b+2896, b+352)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ck
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	af = base.I32_trunc_sat_f64_u(c9)
	y = c + af
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if ag < 1 {
		goto u
	}
	n = 0
	E = c
	ah = ag
S:
	if uint32(ah) <= uint32(n) {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(be) <= uint32(n) {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(E+bf)))
	if h == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(h) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = h
m:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aI
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cl
	if base.I32_wrap_i64(aI) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(af)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cm
	Fn9424(m, b+2896, b+336, n)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
U:
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	cp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	aO = float64(0)
	N = 0
	e = *(*float64)(unsafe.Add(a, uint32(b)+752))
	O = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if O == N {
		j = N
		l = aO
		goto d
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+736))
	F = base.I32_trunc_sat_f64_u(da)
	if O != 7 {
		goto V
	}
	if F == 0 {
		j = N
		l = aO
		goto d
	}
V:
	aj = base.I32_wrap_i64(O)
	if aj != 72 {
		goto W
	}
	if o != 1 {
		goto n
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	f = base.I32_trunc_sat_f64_u(e)
X:
	if 2147483646 < uint32(f) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto w
	}
	G = c + F
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bh) <= uint32(f) {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bi) <= uint32(f) {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bj+f<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto Y
	}
	j = 1
	l = base.F64_reinterpret_i64(i)
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if am != 72 {
		goto Z
	}
	if o != 1 {
		goto o
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto x
	}
	g = base.I32_trunc_sat_f64_u(e)
aa:
	if 2147483646 < uint32(g) {
		goto y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto y
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ao = base.I32_trunc_sat_f64_u(dd)
	H = c + ao
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bo) <= uint32(g) {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(bp) <= uint32(g) {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bq+g<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto ab
	}
	p = 1
	q = base.F64_reinterpret_i64(k)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	if j != 1 {
		goto ac
	}
	if p != 1 {
		goto b
	}
	if base.F64_eq(l, q) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
B:
	s = base.I32_trunc_sat_f64_u(c2)
	goto C
q:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	Fn9162(m, b+2896, b+32, 262352, 2989104)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto E
r:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bS
	Fn9207(m, b+2896, b+592)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bU
	Fn9207(m, b+752, b+576)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = base.B2i32(aw == 0) | base.B2i32(V != 0)
	aD = J
	goto F
I:
	u = base.I32_trunc_sat_f64_u(c5)
	goto J
s:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	Fn9162(m, b+2896, b+480, 245184, 2989176)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto L
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
M:
	if aE == 0 {
		goto k
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	a8 = Fn10003(m, b+416)
	a = m.M
	if a8 != 0 {
		goto N
	}
	goto k
O:
	w = base.I32_trunc_sat_f64_u(c7)
	goto P
t:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ce
	Fn9162(m, b+2896, b+400, 262352, 2989248)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto R
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto i
l:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aH
	goto m
T:
	if h&4398046511104 != 0 {
		ai = b + 2896
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto m
g:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	j = cE
	l = dc
	goto d
n:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cD
	Fn9878(m, b+2896, b+288, b+272)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto g
W:
	if aj&-129 != 67 {
		goto n
	}
	if o != 1 {
		goto n
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cz
	Fn9060(m, b+2896, b+320, b+304)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto g
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ad
	}
	ak = 0
ae:
	f = ak
	goto X
ad:
	ak = -1
	goto ae
w:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	Fn9878(m, b+2896, b+256, b+240)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(F)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	cr = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cr
	Fn9424(m, b+2896, b+224, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto g
Y:
	if i&4398046511104 == 0 {
		goto af
	}
	al = b + 2896
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	db = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	P = cq
	aP = db
ag:
	if base.I32_wrap_i64(P) != 0 {
		j = P
		l = aP
		goto d
	}
	goto e
af:
	P = int64(uint64(i)>>43) & 255
	aP = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ag
h:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	df = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	p = cT
	q = df
	goto z
o:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cS
	Fn9878(m, b+2896, b+176, b+160)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto h
Z:
	if am&-129 != 67 {
		goto o
	}
	if o != 1 {
		goto o
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cO
	Fn9060(m, b+2896, b+208, b+192)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto h
x:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ah
	}
	an = 0
ai:
	g = an
	goto aa
ah:
	an = -1
	goto ai
y:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	Fn9878(m, b+2896, b+144, b+128)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto h
f:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(ao)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	cG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	Fn9424(m, b+2896, b+112, g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto h
ab:
	if k&4398046511104 == 0 {
		goto aj
	}
	ap = b + 2896
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	de = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	Q = cF
	aQ = de
ak:
	if base.I32_wrap_i64(Q) != 0 {
		p = Q
		q = aQ
		goto z
	}
	goto f
aj:
	Q = int64(uint64(k)>>43) & 255
	aQ = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ak
c:
	ar = n + 1
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if ar < as {
		n = ar
		E = E + 8
		ah = as
		goto S
	}
	goto u
ac:
	aq = base.I32_wrap_i64(p)
	I = base.I32_wrap_i64(j)
	if I&-129 != 67 {
		goto al
	}
	if aq&-129 == 67 {
		goto am
	}
al:
	if I != aq {
		goto b
	}
	if I != 4 {
		goto an
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	bv = Fn10146(m, b+96, b+80)
	a = m.M
	if bv == 0 {
		goto c
	}
	goto b
an:
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(q) {
		goto c
	}
	goto b
am:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	bw = Fn10130(m, b+64, b+48)
	a = m.M
	if bw == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a5, b, a6, a7, a8, S, c, h, a9, i, A, ba, T, U, V, bb int32
	var bc, W, j, bd, k, B, be, X, Y, Z, bf, bg, aa, l, bh, n int32
	var C, bi, ab, ac, ad, bj, bk, ae, o, bl, p, D, bm, af, ag, ah int32
	var bn, bo, ai, q, bp, r, E, bq, aj, ak, al, br, bs, bt, bu, s int32
	var bv, bw, bx, by, am, an, ao, bz, ap, aq, ar, as, g, bA, t, F int32
	var bB, at, au, av, aw, bC, bD, ax, u, bE, v, G, bF, ay, az, aA int32
	var bG, bH, bI, bJ, aB, w, bK, x, H, bL, aC, aD, aE, bM, bN, bO int32
	var bP int32
	var d, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, I, J, aF, aG, b0 int64
	var b1, b2, b3, b4, b5, aH, aI, b6, b7, b8, b9, ca, cb, aJ, aK, cc int64
	var cd, ce, cf, cg, ch, ci, cj, K, L, aL, aM, ck, cl, cm, cn, co int64
	var cp, aN, aO, cq, cr, aP, aQ, cs, ct, aR, cu, cv, cw, aS, aT, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, y, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, N, O, cX, cY, cZ, c0 int64
	var z, aU, c1, c2, c3, aV, c4, c5, c6, c7, c8, c9, aW, aX, da, db int64
	var dc, dd, aY int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, e, aZ, P, a0 float64
	var f, a1, Q, a2, R, dq, dr, ds, dt, a3, a4, du, dv float64
	a5 = m.G0
	b = a5 - 2944
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a6-(b+864)) < 131073 {
		goto c
	}
	Fn8678(m, b+864)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	d = 0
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
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bT
	Fn3728(m, b+2928, l1, b+640, b+624)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bV
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	de = *(*float64)(unsafe.Add(a, uint32(l3)))
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bW == 7 {
		goto n
	}
	h = S
o:
	if h == 0 {
		i = S
		goto p
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a9
p:
	if i == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[34])))
	if int32(uint32(A)>>16) != i {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	T = c + ba
	U = A & 65535
	V = U << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bX
	df = *(*float64)(unsafe.Add(a, uint32(T+V+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = df
q:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	aF = 4683248282477002752
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	Fn9870(m, b+2928, b+592, b+576, b+560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	W = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l3)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b2 == 7 {
		goto r
	}
	j = W
s:
	if j == 0 {
		k = W
		goto t
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bd
t:
	if k == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[35])))
	if int32(uint32(B)>>16) != k {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	X = c + be
	Y = B & 65535
	Z = Y << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = b3
	dh = *(*float64)(unsafe.Add(a, uint32(X+Z+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dh
u:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b7
	Fn9881(m, b+2928, b+528, b+512)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aa = 0
	di = *(*float64)(unsafe.Add(a, uint32(l3)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b8 == 7 {
		goto v
	}
	l = aa
w:
	if l == 0 {
		n = aa
		goto x
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bh
x:
	if n == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[36])))
	if int32(uint32(C)>>16) != n {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ab = c + bi
	ac = C & 65535
	ad = ac << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = b9
	dj = *(*float64)(unsafe.Add(a, uint32(ab+ad+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dj
y:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	Fn9881(m, b+2928, b+480, b+464)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	ae = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l3)))
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cg == 7 {
		goto z
	}
	o = ae
A:
	if o == 0 {
		p = ae
		goto B
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bl
B:
	if p == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[37])))
	if int32(uint32(D)>>16) != p {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	af = c + bm
	ag = D & 65535
	ah = ag << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ch
	dl = *(*float64)(unsafe.Add(a, uint32(af+ah+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dl
C:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	aL = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	Fn9870(m, b+2928, b+432, b+416, b+400)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ai = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l3)))
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cm == 7 {
		goto D
	}
	q = ai
E:
	if q == 0 {
		r = ai
		goto F
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bp
F:
	if r == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[38])))
	if int32(uint32(E)>>16) != r {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aj = c + bq
	ak = E & 65535
	al = ak << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cn
	dn = *(*float64)(unsafe.Add(a, uint32(aj+al+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dn
G:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cr
	Fn9881(m, b+2928, b+368, b+352)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt == 0 {
		goto H
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	aQ = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	Fn9303(m, b+816, b+336, b+320, 1230706525)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	s = c + l1
	do = *(*float64)(unsafe.Add(a, uint32(s)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = do
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(s)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	cu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cu
	Fn10157(m, b+768, b+304, 442360, 6221976)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cw
	Fn10157(m, b+752, b+288, 442424, 6222048)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if base.I32_wrap_i64(aS) == 4 {
		goto I
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if aT&4294967295 != 4 {
		goto J
	}
I:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cA
	Fn9070(m, b+2928, 7, b+240, b+224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	y = cB
	R = dp
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = R
	as = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l3)))
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cG == 7 {
		goto L
	}
	g = as
M:
	if g == 0 {
		t = as
		goto N
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	t = bA
N:
	if t == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[39])))
	if int32(uint32(F)>>16) != t {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	at = c + bB
	au = F & 65535
	av = 3
	aw = au << (uint(av) % 32)
	*(*float64)(unsafe.Add(a, uint32(at+aw+F&65528)+8)) = R
	*(*uint8)(unsafe.Add(a, uint32(at+au+aw&524224))) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < uint32(av) {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	Fn10157(m, b+848, b+176, 146776, 3888960)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cS
	ax = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l3)))
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT == 7 {
		goto O
	}
	u = ax
P:
	if u == 0 {
		v = ax
		goto Q
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bE
Q:
	if v == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[40])))
	if int32(uint32(G)>>16) != v {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ay = c + bF
	az = G & 65535
	aA = az << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cU
	ds = *(*float64)(unsafe.Add(a, uint32(ay+aA+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = ds
R:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	Fn9870(m, b+2928, b+144, b+128, b+112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	dt = *(*float64)(unsafe.Add(a, uint32(s)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dt
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(s)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	Fn9870(m, b+672, b+96, b+80, b+64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aV+-1) {
		goto S
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto b
	}
l:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bO == 0 {
		goto T
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
U:
	m.G0 = b + 2944
	return
a:
	return
n:
	h = base.I32_trunc_sat_f64_u(de)
	goto o
d:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	Fn9162(m, b+2928, b+608, 444072, 3888528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto q
r:
	j = base.I32_trunc_sat_f64_u(dg)
	goto s
e:
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	Fn9162(m, b+2928, b+544, 444576, 3888600)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto u
v:
	l = base.I32_trunc_sat_f64_u(di)
	goto w
f:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cb
	Fn9162(m, b+2928, b+496, 444040, 3888672)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto y
z:
	o = base.I32_trunc_sat_f64_u(dk)
	goto A
g:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cj
	Fn9162(m, b+2928, b+448, 444072, 3888744)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto C
D:
	q = base.I32_trunc_sat_f64_u(dm)
	goto E
h:
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cp
	Fn9162(m, b+2928, b+384, 444040, 3888816)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto G
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if aS == 1 {
		am = b + 816
		goto V
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn9067(m, b+2928, b+272)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = b + 2928
V:
	e = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
X:
	if aT == 1 {
		ap = b + 752
		goto Y
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	Fn9067(m, b+688, b+256)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ap = b + 688
Y:
	f = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aa:
	y = 1
	R = base.F64_convert_i32_s(ar | ao)
	goto K
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		an = 0
		goto ab
	}
	aZ = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aZ)), e)
	if base.F64_lt(P, float64(0)) != 0 {
		goto ac
	}
	a0 = P
ad:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
ab:
	ao = an
	goto X
ac:
	a0 = base.F64_add(P, aZ)
	goto ad
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aq = 0
		goto ae
	}
	a1 = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a1)), f)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto af
	}
	a2 = Q
ag:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
ae:
	ar = aq
	goto aa
af:
	a2 = base.F64_add(Q, a1)
	goto ag
L:
	g = base.I32_trunc_sat_f64_u(dq)
	goto M
i:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cK
	Fn9166(m, b+2928, b+208, 444232, b+192, 3888888, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto j
O:
	u = base.I32_trunc_sat_f64_u(dr)
	goto P
k:
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	Fn9162(m, b+2928, b+160, 443768, 3889032)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto R
b:
	aB = 0
	du = *(*float64)(unsafe.Add(a, uint32(l3)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c6 == 7 {
		goto ah
	}
	w = aB
ai:
	if w == 0 {
		x = aB
		goto aj
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bK
aj:
	if x == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[41])))
	if int32(uint32(H)>>16) != x {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aC = c + bL
	aD = H & 65535
	aE = aD << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c7
	dv = *(*float64)(unsafe.Add(a, uint32(aC+aE+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dv
ak:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	Fn9881(m, b+2928, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto l
S:
	if aV == 0 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5
	bJ = Fn10003(m, b+48)
	a = m.M
	if bJ != 0 {
		goto l
	}
	goto b
ah:
	w = base.I32_trunc_sat_f64_u(du)
	goto ai
m:
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	Fn9162(m, b+2928, b+32, 268064, 3889104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ak
T:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto U
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aq, a, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, s, t, u, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ int32
	var aR, v, d, aS, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, a2, a3 int32
	var w, a4, a5 int32
	var c, a6, a7, a8, a9, ba, bb, x, bc, bd, y, z, be, bf, bg, bh int64
	var bi, bj, bk, bl, A, bm, bn, bo, bp, bq, br, bs, bt, B, bu, bv int64
	var bw, bx, by, bz, C, D, bA, bB, E, bC, bD, F, G, bE, bF, bG int64
	var bH, H, I, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, g, J, K, bR int64
	var bS, bT, bU, bV, bW, bX, bY, L, N, bZ, b0, b1, b2, l, n, O int64
	var P, b3, b4, Q, R, b5, b6, b7, b8, b9, ca, S, cb, cc, cd, ce int64
	var cf, cg, ch, ci, T, cj, ck, cl, cm, cn, U, V, co, cp, W, cq int64
	var cr, cs, ct, X, Y, cu, cv, Z, aa, f, cw, cx, cy, cz, cA, o int64
	var h, cB, i, cC, cD, cE, cF, cG, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, cH, cI, p, cJ, ak, al, cK, am float64
	var an, ao, q, ap, j, cL, r float64
	aq = m.G0
	a = aq - 3296
	m.G0 = a
	if 33030144 <= uint32(a+1248) {
		goto g
	}
	ar = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ar-(a+1248)) < 131073 {
		goto g
	}
	Fn8678(m, a+1248)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a7
	Fn10157(m, a+1216, a+848, 105344, 4555824)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bb
	Fn9881(m, a+1024, a+832, a+816)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if 1 < uint64(x+-1) {
		goto o
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto h
	}
	e = l2
c:
	bV = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bY
	Fn10157(m, a+960, a+400, 211104, 4556256)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = L
	bZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b0
	Fn9881(m, a+960, a+384, a+368)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b2
	Fn10157(m, a+960, a+352, 268120, 4556328)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	Fn10157(m, a+960, a+336, 433120, 4556400)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = O
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b4
	Fn10157(m, a+960, a+320, 214592, 4556472)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = Q
	Fn10157(m, a+1104, a+304, 368, 4556544)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ca
	Fn9870(m, a+1056, a+288, a+272, a+256)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = S
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cb
	if base.I32_wrap_i64(S) != 0 {
		goto p
	}
	cI = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.I32_trunc_sat_f64_u(cI) == 0 {
		goto b
	}
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 37
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = p
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	d = v + l1
	cc = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cc
	cJ = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = cJ
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ce
	Fn10157(m, a+1136, a+240, 268120, 4556616)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ci
	Fn9886(m, a+880, a+224, a+208)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if 1 < uint64(T+-1) {
		goto q
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+880))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto i
	}
b:
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(b, uint32(l0))) = ab
	m.G0 = a + 3296
	return
a:
	return
j:
	Fn10017(m, 42, 97192)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = y
	z = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = z
	be = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = y
	Fn9900(m, a+1200, a+784, a+768)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bh
	Fn10157(m, a+1184, a+752, 105288, 4555896)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bl
	Fn9881(m, a+992, a+736, a+720)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if 1 < uint64(A+-1) {
		goto r
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+992))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto d
	}
e:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bx
s:
	by = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bz
	Fn10157(m, a+960, a+624, 105288, 4556040)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = C
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bB
	Fn9881(m, a+944, a+608, a+592)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(E+-1) {
		goto t
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto k
	}
l:
	H = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(l1)
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	t = *(*int32)(unsafe.Add(b, uint32(s+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(t)
	u = s + t
	I = int64(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[42]))))
	cH = *(*float64)(unsafe.Add(b, uint32(u)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = I
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bI
	Fn10157(m, a+1120, a+528, 6328, 4556112)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bM
	Fn10157(m, a+1088, a+512, 105264, 4556184)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bQ
	Fn9881(m, a+1072, a+496, a+480)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = g
	J = 4693373685057191936
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = K
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bU
	Fn9876(m, a+960, a+464, a+448, a+432, a+416)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = a + 1152
	goto c
o:
	if x == 0 {
		e = l2
		goto c
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bd
	av = Fn10003(m, a+800)
	b = m.M
	if av == 0 {
		e = l2
		goto c
	}
	goto h
d:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bp
	Fn10157(m, a+1168, a+688, 105264, 4555968)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bt
	Fn9881(m, a+976, a+672, a+656)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if 1 < uint64(B+-1) {
		goto u
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+976))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto e
	}
	goto b
r:
	if A == 0 {
		goto d
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bn
	az = Fn10003(m, a+704)
	b = m.M
	if az != 0 {
		goto e
	}
	goto d
u:
	if B == 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bv
	aC = Fn10003(m, a+640)
	b = m.M
	if aC == 0 {
		goto b
	}
	goto e
k:
	F = 4682409355105009664
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = G
	Fn9900(m, a+960, a+560, a+544)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bH
	goto s
t:
	if E == 0 {
		goto l
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bD
	aF = Fn10003(m, a+576)
	b = m.M
	if aF == 0 {
		goto l
	}
	goto k
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = p
	cl = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cl
	cK = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = cK
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cn
	Fn10157(m, a+960, a+176, 183536, 4556688)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = V
	co = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	Fn9886(m, a+864, a+160, a+144)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if 1 < uint64(W+-1) {
		goto v
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+864))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto f
	}
	goto b
q:
	if T == 0 {
		goto b
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ck
	aU = Fn10003(m, a+192)
	b = m.M
	if aU == 0 {
		goto b
	}
	goto i
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = p
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	ao = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = base.I64_extend_i32_u(k)
	if k == 0 {
		goto j
	}
	if k != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto j
	}
w:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ct
	Fn10157(m, a+960, a+112, 183536, 4556760)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = X
	cu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cv
	Fn10157(m, a+960, a+96, 214592, 4556832)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Z
	Fn10157(m, a+960, a+80, 128032, 4556904)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = f
	cw = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cw
	if f == 0 {
		goto m
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if f != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto m
	}
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = q
	h = f
	j = q
y:
	if h != 7 {
		i = h
		r = j
		goto n
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		i = h
		r = j
		goto n
	}
z:
	a3 = *(*int32)(unsafe.Add(b, uint32(d)))
	w = v + a3
	cB = int64(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[28]))))
	cL = *(*float64)(unsafe.Add(b, uint32(w)+uint32(_consts[27])))
	i = cB
	r = cL
n:
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = i
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a))) = cG
	Fn9901(m, a+960, a+32, a+16, a)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
v:
	if W == 0 {
		goto f
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cr
	aX = Fn10003(m, a+128)
	b = m.M
	if aX != 0 {
		goto b
	}
	goto f
m:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cy
	Fn10157(m, a+1040, a+64, 183536, 4556976)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cA
	Fn10157(m, a+960, a+48, 128032, 4557048)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = o
	ap = *(*float64)(unsafe.Add(b, uint32(a)+960))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = ap
	if o == 0 {
		goto z
	}
	h = o
	j = ap
	goto y
}
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ay, b, az, aA, e, r, j, aB, aC, aD, aE, aF, B, f, C, s int32
	var aG, aH, aI, D, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, E, k, aS int32
	var l, t, aT, F, G, H, aU, I, J, aV, aW, K, n, aX, o, u int32
	var aY, L, N, O, aZ, a0, v, a1, P, p, a2, a3, a4, Q, q, R int32
	var S, w, a5, a6, i, T, U, a7, a8, a9, V, W, X, Y, Z, ba int32
	var aa, ab, bb, bc, bd, be, bf int32
	var d, bg, bh, ac, bi, bj, bk, bl, bm, g, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ad, ae, bD, af, bE, bF int64
	var bG, x, bH, ag, bI, bJ, ah, ai, bK, bL, bM, bN, y, bO, bP, bQ int64
	var z, bR, bS, bT, bU, bV, bW, bX, bY, bZ, aj, ak, al, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, am, an int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, ao, cQ, cR, cS, ap, aq, cT, cU, cV, cW, ar, as, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, at int64
	var c, c5, c6, c7, c8, c9, au, av, da, db, dc, dd, de, df, dg, dh float64
	var h, di, dj, aw, A, ax, dk float64
	_ = aB
	ay = m.G0
	b = ay - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+912)) < 131073 {
		goto g
	}
	Fn8678(m, b+912)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	r = e + l1
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aB = base.B2i32(j != 72)
	c = float64(0)
s:
	if j != 72 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	c5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(c5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aC)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = c
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ac
	bi = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bi != ac {
		goto v
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_lt(c, c6) != 0 {
		goto h
	}
w:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	dk = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cQ
	Fn10157(m, b+864, b+640, 376, 3199776)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cS
	Fn8763(m, b+720, b+624)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	aq = 4688372006662438912
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ap
	cT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cW
	Fn9218(m, b+2960, b+608, b+592, b+576)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = as
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c4
	Fn9933(m, b+2960, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
		*(*int64)(unsafe.Add(a, uint32(l0))) = at
		m.G0 = b + 2976
		return
	}
a:
	return
t:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bh
	Fn9872(m, b+896, b+688)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto u
h:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c
	if j != 72 {
		goto x
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(c)
y:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = base.I32_trunc_sat_f64_u(c7)
	s = e + C
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aG) <= uint32(f) {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aH) <= uint32(f) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aI+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ae
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	if base.I32_wrap_i64(ae) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(C)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	Fn9424(m, b+832, b+384, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bG
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	bH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bH
	if x == 0 {
		goto B
	}
	if x != 7 {
		goto k
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(c8) != 0 {
		goto k
	}
B:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ag
C:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	aO = Fn10129(m, b+352, 102184, 18)
	a = m.M
	if aO == 0 {
		goto c
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	Fn10157(m, b+2960, b+336, 207456, 3199416)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bO
	if y == 0 {
		goto b
	}
	if y != 7 {
		goto D
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(c9) == 0 {
		goto b
	}
D:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	Fn10157(m, b+2960, b+320, 244688, 3199488)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = z
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bR
	if 1 < uint64(z+-1) {
		goto E
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+832))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto l
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	K = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto F
	}
	n = K
G:
	if n == 0 {
		o = K
		goto H
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = aX
H:
	if o == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+3199704+o<<2&28)))
	if int32(uint32(u)>>16) != o {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	L = e + aY
	N = u & 65535
	O = N << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ce
	de = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = de
I:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	Fn9870(m, b+784, b+176, b+160, b+144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if v == 72 {
		goto J
	}
	if v == 81 {
		goto K
	}
	if v != 0 {
		goto L
	}
	Fn10017(m, 42, 96824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	aE = Fn10149(m, b+672, b+656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != -1 {
		goto w
	}
	goto h
d:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ad
	goto e
x:
	if j&-129 != 67 {
		goto M
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	Fn9060(m, b+2960, b+448, b+432)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bw
	goto f
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto N
	}
	B = 0
O:
	f = B
	goto y
N:
	B = -1
	goto O
j:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	Fn9878(m, b+848, b+416, b+400)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
z:
	if g&4398046511104 != 0 {
		D = b + 2960
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
M:
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	Fn9878(m, b+2960, b+480, b+464)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	goto f
k:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	Fn10157(m, b+2960, b+368, 97528, 3199344)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	goto C
c:
	c = base.F64_add(c, float64(1))
	goto s
l:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bV
	E = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bW == 7 {
		goto P
	}
	k = E
Q:
	if k == 0 {
		l = E
		goto R
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = aS
R:
	if l == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+3199560+l<<2&28)))
	if int32(uint32(t)>>16) != l {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	F = e + aT
	G = t & 65535
	H = G << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bX
	db = *(*float64)(unsafe.Add(a, uint32(F+H+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = db
S:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(I)
	J = e + I
	al = int64(*(*uint8)(unsafe.Add(a, uint32(J)+144)))
	dc = *(*float64)(unsafe.Add(a, uint32(J)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	Fn10157(m, b+752, b+272, 235848, 3199632)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	Fn9876(m, b+2960, b+256, b+240, b+224, b+208)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
E:
	if z == 0 {
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bT
	aR = Fn10003(m, b+304)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto l
P:
	k = base.I32_trunc_sat_f64_u(da)
	goto Q
n:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	Fn9162(m, b+2960, b+288, 269240, 3199560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto S
F:
	n = base.I32_trunc_sat_f64_u(dd)
	goto G
m:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	Fn9162(m, b+2960, b+192, 279488, 3199704)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto I
L:
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	Fn9292(m, b+768, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
K:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if cz != 1 {
		goto T
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+784))
	h = dg
U:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	q = base.I32_trunc_sat_f64_u(c)
V:
	if base.F64_ne(c, base.F64_convert_i32_u(q)) != 0 {
		goto p
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+848))
	R = e + base.I32_trunc_sat_f64_u(di)
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != -1 {
		Z = S
		goto W
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	w = b + 112
	a5 = 0
	a6 = m.G0
	i = a6 - 16
	m.G0 = i
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = *(*float64)(unsafe.Add(a, uint32(w)))
	U = T + base.I32_trunc_sat_f64_u(dj)
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7-a8+T)))
	if a9&2147483647 == 2147483646 {
		Y = a5
		goto X
	}
	cG = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cH
	V = Fn9061(m, i)
	a = m.M
	W = 0
	if W < V {
		goto Y
	}
	X = W
Z:
	Y = X
X:
	m.G0 = i + 16
	Z = Y
W:
	if uint32(Z) <= uint32(q) {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
ab:
	*(*uint8)(unsafe.Add(a, uint32(e+ba+q)+4)) = uint8(ab)
p:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cJ
	goto c
J:
	df = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto q
	}
	p = base.I32_trunc_sat_f64_u(c)
ac:
	if 2147483646 < uint32(p) {
		goto r
	}
	if base.F64_ne(c, base.F64_convert_i32_u(p)) != 0 {
		goto r
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	Fn10112(m, base.I32_trunc_sat_f64_u(df), p, b+48)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
ad:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cy
	goto c
q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ae
	}
	P = 0
af:
	p = P
	goto ac
ae:
	P = -1
	goto af
r:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	Fn9292(m, b+2960, b+96, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cw
	goto ad
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if a3 != 1 {
		goto ag
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cB
ah:
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	h = dh
	goto U
ag:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	Fn9062(m, b+2960, b+128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto ah
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ai
	}
	Q = 0
aj:
	q = Q
	goto V
ai:
	Q = -1
	goto aj
Y:
	X = V
	goto Z
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aa = 0
		goto ak
	}
	aw = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aw)), h)
	if base.F64_lt(A, float64(0)) != 0 {
		goto al
	}
	ax = A
am:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
ak:
	ab = aa
	goto ab
al:
	ax = base.F64_add(A, aw)
	goto am
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, j, c, d, C, e, h, D, k, l, n, E int32
	var F, o, f, G, g, i, H, p, q, r, I, J int32
	var s, K, L, N, O, P, Q, t, u, R, S, v, T, U, V, W int64
	var w, x, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah float64
	y = m.G0
	b = y - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn4902(m, b+160, l1, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if N == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
i:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	ae = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ae
j:
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn9900(m, l0, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto k
	}
	if v != 7 {
		goto d
	}
	af = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto d
	}
k:
	o = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if T == 7 {
		goto l
	}
	f = o
m:
	if f == 0 {
		g = o
		goto n
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
n:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[45])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	ah = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ah
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9901(m, b+128, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
d:
	m.G0 = b + 2224
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(ad)
	goto h
c:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn9162(m, b+128, b+96, 887576, 6059832)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
l:
	f = base.I32_trunc_sat_f64_u(ag)
	goto m
e:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn9162(m, b+128, b+48, 887576, 6059904)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, b, ag, ah, f, t, d, e, ai, aj, ak, al, am, an, u, g int32
	var v, ao, w, h, ap, x, y, z, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, o, p, aB, aC, aD, A, q, aE, aF, B, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var c, C, D, E, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, r, be, bf, bg, bh, bi, bj, bk int64
	var bl, i, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, F, bw, bx, by int64
	var bz, G, H, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, j, bO, bP, bQ, bR, bS, bT, bU, bV, k, bW, bX, bY, s, bZ int64
	var I, b0, b1, J, K, L, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var N, O, cc, cd, ce, cf, cg, ch, l, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, P, cs, ct, cu, cv, Q, R, cw, cx, cy, cz, cA, cB int64
	var cC, cD, S, T, cE, cF, cG, cH, cI, cJ, n, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, U, V, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, W, X, c4, Y, Z, aa, ab, ac, c5, ad float64
	var ae float64
	af = m.G0
	b = af - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+1152)) < 131073 {
		goto h
	}
	Fn8678(m, b+1152)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	t = 3
	d = Fn10114(m, l1, t)
	a = m.M
	e = f + d
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cY
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(t) {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	cZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cZ
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	c0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = c0
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ai != 2 {
		goto u
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
d:
	m.G0 = b + 3200
	return
a:
	return
u:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aX
	Fn10157(m, b+1120, b+880, 481304, 4408944)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aY
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if ak != 0 {
		goto i
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(c1) != 0 {
		goto i
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	Fn10157(m, b+1104, b+32, 482208, 4409016)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn9889(m, l0, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	Fn8719(m, b+1024, b+864)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_ne(c2, float64(0)) != 0 {
		goto v
	}
	u = 0
	g = Fn10106(m, u, 2)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bd
	Fn10109(m, g, u, b+640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+g))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(g)
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = Fn10113(m, v+4487, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ao)
	y = g
	z = v
w:
	aq = *(*int32)(unsafe.Add(a, uint32(f+y)+12))
	if aq == 0 {
		goto x
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bf
	Fn10157(m, b+1056, b+624, 97256, 4409160)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	Fn9870(m, b+1072, b+608, b+592, b+576)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
y:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bt
	o = z
j:
	k = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bW
	p = base.I32_wrap_i64(k)
	if p != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aB = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(c4))))
	Y = base.F64_convert_i32_u(aB)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = Y
	aa = Y
A:
	if base.F64_eq(aa, float64(1)) != 0 {
		goto k
	}
b:
	if k == 0 {
		goto l
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	B = base.I32_trunc_sat_f64_u(c5)
	if k != 7 {
		goto B
	}
	if B == 0 {
		goto l
	}
B:
	aG = Fn10113(m, o+4488, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aG)
	if p == 81 {
		goto C
	}
	if p != 72 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+B)+12))
	if aH == 0 {
		goto E
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	Fn10157(m, b+1024, b+208, 266656, 4410168)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	Fn9870(m, b+1024, b+192, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ch
F:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cp
m:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto d
n:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bV
	o = h
	goto j
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	Fn9106(m, b+1024, b+752, b+736, b+720)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bT
	goto n
o:
	Fn10017(m, 42, 97192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
	Fn10157(m, b+1040, b+704, 97256, 6249192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	Fn9870(m, b+1104, b+688, b+672, b+656)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = h
	goto j
H:
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bv
	Fn8778(m, b+992, b+848)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(F+-1) {
		goto I
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+992))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto p
	}
	goto e
v:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if r == 0 {
		goto o
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	w = base.I32_trunc_sat_f64_u(c3)
	if r != 7 {
		goto J
	}
	if w == 0 {
		goto o
	}
J:
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = Fn10113(m, h+4487, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ap)
	x = base.I32_wrap_i64(r)
	if x == 81 {
		goto H
	}
	if x != 72 {
		goto G
	}
	y = w
	z = h
	goto w
x:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	Fn8733(m, b+1024, b+560, b+544, b+528)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = br
	goto y
p:
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bz
	Fn10157(m, b+1024, b+816, 97256, 4409232)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bA
	Fn9870(m, b+1024, b+800, b+784, b+768)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bF
	goto n
I:
	if F == 0 {
		goto e
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bx
	au = Fn10003(m, b+832)
	a = m.M
	if au == 0 {
		goto e
	}
	goto p
c:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cV
	Fn10157(m, b+1024, b+400, 482208, 4409304)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cX
	Fn9889(m, l0, b+384, b+368)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
k:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = I
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b1
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn9878(m, b+960, b+496, b+480)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+960))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	L = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if L != 1 {
		goto K
	}
	if K != 1 {
		goto b
	}
	if base.F64_eq(ab, ac) != 0 {
		goto c
	}
	goto b
L:
	if base.I32_wrap_i64(s) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(Z) != 1 {
		goto b
	}
	goto k
z:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bY
	Fn9872(m, b+1024, b+512)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = s
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bZ
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if s != 1 {
		goto L
	}
	aa = Z
	goto A
K:
	A = base.I32_wrap_i64(K)
	q = base.I32_wrap_i64(L)
	if q&-129 != 67 {
		goto M
	}
	if A&-129 == 67 {
		goto N
	}
M:
	if q != A {
		goto b
	}
	if q != 4 {
		goto O
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	aE = Fn10146(m, b+464, b+448)
	a = m.M
	if aE == 0 {
		goto c
	}
	goto b
O:
	if base.I32_trunc_sat_f64_u(ab) == base.I32_trunc_sat_f64_u(ac) {
		goto c
	}
	goto b
N:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	aF = Fn10130(m, b+432, b+416)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto c
q:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cR
	goto m
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	Fn9629(m, b+1024, b+256, b+240, b+224)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cP
	goto q
l:
	Fn10017(m, 42, 97192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	Fn10157(m, b+1024, b+96, 266656, 6249408)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	Fn9870(m, b+1024, b+80, b+64, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cJ
	goto m
C:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	Fn8778(m, b+912, b+352)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(P+-1) {
		goto P
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto g
	}
	goto f
E:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn9195(m, b+1024, b+144, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cn
	goto F
g:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	Fn10157(m, b+1024, b+320, 266656, 4410240)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cz
	Fn9870(m, b+1024, b+304, b+288, b+272)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cB
	goto q
P:
	if P == 0 {
		goto f
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	aL = Fn10003(m, b+336)
	a = m.M
	if aL == 0 {
		goto f
	}
	goto g
	goto g
}
func Fn6661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, bc, b, ae, e, c, j, p, n, J, af, bd, be, K, d, z int32
	var bf, A, L, bg, ag, ah, ai, bh, bi, bj, aj, N, ak, al, g, bk int32
	var o, bl, bm, bn, r, bo, bp, am, O, an, ao, v, ap, w, bq, B int32
	var P, br, aq, ar, as, at, bs, bt, au, av, bu, bv, aw, Q, R, x int32
	var ax, bw, bx, ay, by, az, bz, aA, aB, k, h, i, l, f, aC, bA int32
	var bB, bC, bD, aD, bE, bF, bG, bH, bI, aE, S, aF, aG, C, aH, y int32
	var bJ, D, T, bK, aI, aJ, aK, aL, bL, bM, bN, bO, aM, aN, U, aO int32
	var aP, bP, V, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var E, bY, bZ, b0, b1, W, b2, aQ, aR, b3, b4, b5, b6, F, b7, b8 int64
	var aS, aT, b9, ca, X, cb, aU, aV, cc, cd, ce, cf, cg, G, ch, ci int64
	var cj, ck, cl, H, cm, cn, co, cp, aW, aX, aY, aZ, cq, cr, cs, ct int64
	var a0, a1, a2, cu, cv, cw, cx, cy, I, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, a3 int64
	var cJ, cK, cL, s, a4, Y, a5, a6, Z, a7, cM, t, a8, aa, a9, ab float64
	var cN, cO, u, ba, ac, bb, ad, cP float64
	_, _, _ = bv, bw, bC
	q = 0
	bc = m.G0
	b = bc - 2848
	m.G0 = b
	ae = -1
	e = q
	c = q
	j = q
	p = q
	n = q
	J = q
	af = q
m:
	if ae == 1 {
		k = e
		h = j
		i = p
		l = n
		f = J
		aC = af
		goto c
	}
	if 33030144 <= uint32(b+704) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bd-(b+704)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = J
	Fn8678(m, b+704)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto n
	}
	z = K
o:
	if z == 0 {
		A = K
		goto p
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+z)+6)))
	A = bf
p:
	if A == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+A<<2&28)+uint32(_consts[46])))
	if int32(uint32(L)>>16) != A {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+z)+12))
	ag = d + bg
	ah = L & 65535
	ai = ah << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	cK = *(*float64)(unsafe.Add(a, uint32(ag+ai+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = cK
q:
	W = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b2
	if base.I32_wrap_i64(W) != 4 {
		goto r
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aQ
	aR = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	Fn9070(m, b+672, 6, b+320, b+304)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = n
	Z = cL
s:
	a7 = float64(0)
	if base.F64_gt(Z, a7)|base.F64_lt(Z, a7) != 1 {
		goto t
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	Fn9881(m, l0, b+288, b+272)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	m.G0 = b + 2848
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if bX != 2 {
		goto v
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
	goto f
a:
	bO = int32(m.ExcTag)
	cG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bO == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
c:
	if aC != 0 {
		goto y
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn9881(m, b+488, b+144, b+128)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 2
	bB = *(*int32)(unsafe.Add(a, _consts[47]))
	aD = bB
z:
	*(*int32)(unsafe.Add(a, _consts[47])) = aD + -1
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if bE != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
n:
	z = base.I32_trunc_sat_f64_u(cJ)
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	Fn9162(m, b+632, b+352, 244056, 3595632)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto q
r:
	if W != 1 {
		goto B
	}
	aj = b + 688
C:
	s = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
	al = n
E:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	a6 = base.F64_convert_i32_u(ak & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a6
	g = al
	Z = a6
	goto s
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	Fn9067(m, b+600, b+336)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aj = b + 600
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		N = 0
		goto F
	}
	a4 = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), a4)), s)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto G
	}
	a5 = Y
H:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
F:
	ak = N
	al = N
	goto E
G:
	a5 = base.F64_add(Y, a4)
	goto H
t:
	o = l1 + 8
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
I:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	aT = 4687625713145085952
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	Fn9303(m, b+568, b+256, b+240, -1623979936)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	cb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	r = b + 680
	if base.I32_wrap_i64(X) != 4 {
		goto J
	}
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	Fn9070(m, b+536, 7, b+208, b+192)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+544))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+536))
	v = e
	G = ce
	ab = cM
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2760)) = ab
	ap = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ch == 7 {
		goto L
	}
	w = ap
M:
	if w == 0 {
		B = ap
		goto N
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d+w)+6)))
	B = bq
N:
	if B == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+B<<2&28)+uint32(_consts[48])))
	if int32(uint32(P)>>16) != B {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	aq = d + br
	ar = P & 65535
	as = 3
	at = ar << (uint(as) % 32)
	*(*float64)(unsafe.Add(a, uint32(aq+at+P&65528)+8)) = ab
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+at&524224))) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < uint32(as) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	Fn10056(m, w)
	a = m.M
h:
	bt = 0
	au = *(*int32)(unsafe.Add(a, _consts[47]))
	av = au + 1
	*(*int32)(unsafe.Add(a, _consts[47])) = av
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = bt
	bu = *(*int32)(unsafe.Add(a, _consts[49]))
	if au < bu {
		az = av
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	bv = 0
	aw = *(*int32)(unsafe.Add(a, _consts[47]))
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	if aw <= Q {
		ax = Q
		goto O
	}
	R = Q
P:
	if R != 0 {
		goto Q
	}
	x = 8
R:
	if x < aw {
		R = x
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = x
	ax = x
O:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[50]))
	ay = Fn8674(m, bx, ax*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = ay
	if ay != 0 {
		goto S
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if X != 1 {
		goto T
	}
	am = b + 672
U:
	t = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
	ao = e
W:
	v = ao
	G = 1
	ab = base.F64_convert_i32_s(an | 2048)
	goto K
T:
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	Fn9067(m, b+504, b+224)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	am = b + 504
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		O = 0
		goto X
	}
	a8 = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), a8)), t)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto Y
	}
	a9 = aa
Z:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
X:
	an = O
	ao = O
	goto W
Y:
	a9 = base.F64_add(aa, a8)
	goto Z
L:
	w = base.I32_trunc_sat_f64_u(cN)
	goto M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	Fn9166(m, b+2776, b+176, 244056, b+160, 3595704, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto h
i:
	bz = *(*int32)(unsafe.Add(a, _consts[50]))
	aA = bz + az*164 + -164
	aB = b + 372
	if aB == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	k = v
	h = r
	i = o
	l = g
	f = d
	aC = 0
	goto c
S:
	by = *(*int32)(unsafe.Add(a, _consts[47]))
	az = by
	goto i
Q:
	x = R << 1
	goto R
aa:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[47]))
	aW = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 1
	aD = bD
	goto z
A:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	aZ = 4687625713145085952
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn9303(m, b+440, b+112, b+96, -1623979936)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ct
	a0 = *(*int64)(unsafe.Add(a, uint32(h)))
	if base.I32_wrap_i64(a0) != 4 {
		goto ab
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	a2 = -4566647823130427392
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	cu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	Fn9070(m, b+408, 6, b+64, b+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	cO = *(*float64)(unsafe.Add(a, uint32(b)+408))
	C = c
	I = cw
	ad = cO
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = ad
	aH = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cz == 7 {
		goto ad
	}
	y = aH
ae:
	if y == 0 {
		D = aH
		goto af
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(f+y)+6)))
	D = bJ
af:
	if D == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+D<<2&28)+uint32(_consts[53])))
	if int32(uint32(T)>>16) != D {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f+y)+12))
	aI = f + bK
	aJ = T & 65535
	aK = 3
	aL = aJ << (uint(aK) % 32)
	*(*float64)(unsafe.Add(a, uint32(aI+aL+T&65528)+8)) = ad
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aL&524224))) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < uint32(aK) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	Fn10056(m, y)
	a = m.M
k:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if bM != 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	cE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	Fn10015(m, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
ab:
	if a0 != 1 {
		goto ag
	}
	aE = b + 672
ah:
	u = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
	aG = c
aj:
	C = aG
	I = 1
	ad = base.F64_convert_i32_s(aF & -2049)
	goto ac
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	cx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	Fn9067(m, b+376, b+80)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = b + 376
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		S = 0
		goto ak
	}
	ba = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), ba)), u)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto al
	}
	bb = ac
am:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
ak:
	aF = S
	aG = S
	goto aj
al:
	bb = base.F64_add(ac, ba)
	goto am
ad:
	y = base.I32_trunc_sat_f64_u(cP)
	goto ae
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = f
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	Fn9166(m, b+2808, b+32, 244056, b+16, 3595776, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto k
w:
	aM = int32(cG)
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = b + 372
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aP == 0 {
		goto l
	}
	if aO == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if bP == aO {
		goto an
	}
	V = 0
ao:
	if V != 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+2844))
		bR = *(*int32)(unsafe.Add(a, uint32(b)+2840))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+2836))
		bT = *(*int32)(unsafe.Add(a, uint32(b)+2832))
		bU = *(*int32)(unsafe.Add(a, uint32(b)+2828))
		bV = *(*int32)(unsafe.Add(a, uint32(b)+2824))
		ae = V
		e = bU
		c = bV
		j = bT
		p = bS
		n = bR
		J = bQ
		af = aN
		goto m
	}
	Fn66(m, U, aN)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	V = aP
	goto ao
v:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto f
}
func Fn8736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, ck, cl, cm, cn, aA, T, aB, aC, co, cp, cq, k, cr, cs, ct int64
	var cu, aD, aE, cv, cw, U, aF, aG, cx, cy, cz, l, cA, cB, cC, cD int64
	var aH, cE, aI, cF, cG, aJ, cH, cI, cJ, cK, cL, V, aK, aL, cM, cN int64
	var cO, n, cP, cQ, cR, cS, aM, aN, cT, aO, cU, cV, aP, aQ, aR, cW int64
	var cX, aS, aT, cY, cZ, aU, c0, c1, aV, aW, c2, c3, aX, c4, c5, c6 int64
	var c7, c8, o, aY, c9, da, db, dc, dd, aZ, a0, de, df, dg, dh, a1 int64
	var a2, di, dj, a3, a4 int64
	var dk, b, p, c, dl, a5, dm, dn, do, dp, a6, dq, dr, ds, dt, du int32
	var a7, dv, e, dw, a8, C, dx, dy, dz, a9, W, dA, dB, dC, dD, dE int32
	var ba, bb, X, dF, dG, dH, dI, dJ, dK, dL, dM, bc, Y, bd, j, D int32
	var Z, be, bf, bg, bh, bi, aa, q, ab, bj, bk, bl, bm, ac, E, r int32
	var bn, bo, bp, ad, ae, bq, br, bs, bt, bu, af, F, bv, bw, dN, bx int32
	var G, ag, dO, by, ah, bz, bA, s, bB, bC, t, bD, bE, ai, dP, dQ int32
	var u, H, f, aj, bF, dR, dS, dT, dU, dV, dW, bG, dX, ak, bH, al int32
	var I, J, dY, bI, dZ, bJ, d0, d1, bK, d2, bL, bM, d3, bN, bO, d4 int32
	var d5, d6, bP, g, am, d7, an, v, bQ, bR, bS, bT, K, bU, d8, d9 int32
	var bV, bW, w, ao, ea, bX, eb, bY, bZ, ec, b0, L, ed, ap, aq, N int32
	var b1, b2, ee, O, ar, P, ef, b3, x, b4, b5, eg, b6, b7, eh, b8 int32
	var as, ei, ej, b9, at, ca, cb, y, cc, ek, el, au, av, aw, em, cd int32
	var en, h, d, eo, ep, eq, i, ce, er, es, et, cf, eu, cg, ev, ew int32
	var ex, ey, ez, eA int32
	var eB, ax, eC, Q, eD, ay, eE, R, eF, az, eG, S, ch, ci, eH, eI float64
	var cj, z, eJ, eK, A, eL float64
	_, _ = dS, er
	B = 0
	dk = m.G0
	b = dk - 608
	m.G0 = b
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	eB = *(*float64)(unsafe.Add(a, uint32(b)+464))
	p = base.I32_trunc_sat_f64_u(eB)
	if p == 0 {
		goto x
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	c = base.I32_wrap_i64(aA)
	if c != 33 {
		goto y
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(T) != 7 {
		k = T
		Q = ax
		goto k
	}
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		k = T
		Q = ax
		goto k
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn9293(m, b+576, b+64, b+48)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	k = cq
	Q = eC
k:
	a5 = base.I32_wrap_i64(k)
	if a5 != 5 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = Q
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9307(m, b+592, b+16, b)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(eD, float64(0)) != 0 {
		goto b
	}
	Fn10017(m, 42, 72232)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 3400)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 608
	return
m:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c8
	bc = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if bc == 5 {
		t = 0
		goto n
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Y = base.I32_trunc_sat_f64_u(eI)
	bd = 2147483647
	if uint32(Y) < uint32(bd) {
		goto B
	}
	j = bd
C:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(D+Y)))
	if bc != 67 {
		goto D
	}
	be = 1
	bf = Z << (uint(be) % 32)
	if be <= bf {
		goto E
	}
	s = 374761393
g:
	bB = (int32(uint32(s)>>15) ^ s) * -2048144777
	bC = (int32(uint32(bB)>>13) ^ bB) * -1028477379
	t = int32(uint32(bC)>>16) ^ bC
n:
	cj = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bD = base.I32_trunc_sat_f64_u(cj)
	if bD == 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+536))
	z = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cj
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	bE = b + 592
	ai = b + 192
	dP = 0
	dQ = m.G0
	u = dQ - 16
	m.G0 = u
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = *(*float64)(unsafe.Add(a, uint32(ai)))
	f = base.I32_trunc_sat_f64_u(eJ)
	aj = H + f
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	if bF == dP {
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if dR&16 == 0 {
		goto F
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = dT + 1
F:
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[55]))
	dW = *(*int32)(unsafe.Add(a, uint32(H+dV+bF*24)+8))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	da = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(u))) = da
	db = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = db
	dX = Fn9161(m, u)
	a = m.M
	if bG == dU {
		goto G
	}
	ak = dW
	bH = bG
	al = dX
H:
	I = H + al
	J = H + ak
	dY = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dY
	bI = 12
	dZ = *(*int32)(unsafe.Add(a, uint32(J+bI)))
	*(*int32)(unsafe.Add(a, uint32(I+4))) = dZ
	bJ = 16
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(J+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(I+bJ))) = uint8(d0)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(J+17))))
	*(*uint8)(unsafe.Add(a, uint32(I+18))) = uint8(d1)
	bK = bH + -1
	if bK != 0 {
		ak = ak + bI
		bH = bK
		al = al + 20
		goto H
	}
G:
	if f == 0 {
		goto d
	}
	d2 = 0
	bL = *(*int32)(unsafe.Add(a, _consts[56]))
	if bL == d2 {
		goto d
	}
	bM = int32(uint32(f) >> 4)
	if uint32(f) < uint32(bL) {
		goto I
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[57]))
	bN = int32(uint32(f) >> 5)
	bO = d3 + bN&134217472 + bN&224
	dc = *(*int64)(unsafe.Add(a, uint32(bO)))
	dd = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	if dc&(int64(1)<<(uint(base.I64_extend_i32_u(bM))%64))&(dd^-1) == 0 {
		goto J
	}
I:
	d4 = *(*int32)(unsafe.Add(a, _consts[58]))
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(f)>>9)))) = uint8(d5)
J:
	d6 = *(*int32)(unsafe.Add(a, _consts[14]))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d6+bM))))
	if bP == 7 {
		goto d
	}
	if bP == 246 {
		goto d
	}
	Fn10053(m, f, 7)
	a = m.M
d:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(bE))) = aZ
	m.G0 = u + 16
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	am = g + bD
	d7 = *(*int32)(unsafe.Add(a, uint32(am)))
	an = d7 * 20
	v = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bQ = an + v
	if base.I32_wrap_i64(o) != 5 {
		goto K
	}
	if an < 1 {
		goto b
	}
	bR = base.I32_trunc_sat_f64_u(z)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto L
	}
	bT = bS
M:
	K = v
N:
	bU = g + K
	d8 = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if d8 != bT {
		goto O
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bU+18))))
	if d9&255 == 5 {
		h = K
		goto e
	}
O:
	bV = K + 20
	if bV < bQ {
		K = bV
		goto N
	}
	goto b
c:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c3
	Fn9295(m, b+592, b+208)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c4
	if base.I32_wrap_i64(aX) != 7 {
		goto b
	}
	goto m
h:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+p)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cV
	X = Fn9209(m, b+448)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if X == -1 {
		goto P
	}
	if X < bb {
		goto Q
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
f:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dK != 0 {
		goto R
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(eH) == 0 {
		goto c
	}
R:
	Fn10017(m, 42, 3400)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 3320)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if 11 < uint32(c+-80) {
		goto S
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(U) != 7 {
		l = U
		R = ay
		goto o
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		l = U
		R = ay
		goto o
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	aG = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aG
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	Fn9293(m, b+576, b+272, b+256)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	l = cz
	R = eE
o:
	a6 = base.I32_wrap_i64(l)
	if a6 != 5 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = R
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	cE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	if aH&4294967167 == 67 {
		goto U
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
V:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	cH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	if base.I32_wrap_i64(aJ) != 1 {
		goto c
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	Fn9227(m, b+592, b+96, b+80)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(eF, float64(0)) != 0 {
		goto b
	}
	Fn10017(m, 42, 3360)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
z:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = Q
	if a5&-129 == 67 {
		cr = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cs
		goto l
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	Fn9072(m, b+576, b+32)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto l
S:
	if 66 < c {
		goto W
	}
	if c == 7 {
		goto m
	}
	if c != 36 {
		goto c
	}
	goto h
T:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = R
	if a6&-129 == 67 {
		cA = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = cA
		cB = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cB
		goto p
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cD
	Fn9072(m, b+576, b+240)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto p
U:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	Fn8938(m, b+592, b+224)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto V
W:
	if c == 67 {
		goto h
	}
	if c == 195 {
		goto h
	}
	if c != 72 {
		goto c
	}
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(V) != 7 {
		n = V
		S = az
		goto q
	}
	if base.I32_trunc_sat_f64_u(az) == 0 {
		n = V
		S = az
		goto q
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	aL = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	Fn9293(m, b+576, b+336, b+320)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	n = cO
	S = eG
q:
	a7 = base.I32_wrap_i64(n)
	if a7 != 5 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = S
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	e = Fn9209(m, b+288)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if e == -1 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = a8 + p
	dx = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(dx) <= uint32(e) {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(dy) <= uint32(e) {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cT = *(*int64)(unsafe.Add(a, uint32(a8+dz+e<<3)))
	if cT == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	W = a9 + p
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(dA) <= uint32(e) {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dB) <= uint32(e) {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int64)(unsafe.Add(a, uint32(a9+dC+e<<3))) = 0
s:
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = S
	if a7&-129 == 67 {
		cP = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cQ
		goto r
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cS
	Fn9072(m, b+576, b+304)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto r
i:
	dD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dD == 0 {
		goto b
	}
	goto c
P:
	if base.I32_wrap_i64(aO) != 195 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ch
	dI = *(*int32)(unsafe.Add(a, uint32(ba+base.I32_trunc_sat_f64_u(ch))))
	if dI != 6 {
		goto j
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c1
	aV = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	dJ = Fn10130(m, b+368, b+352)
	a = m.M
	if dJ == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(bb)
	goto f
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(p)
	ci = base.F64_convert_i32_s(X)
	if aA&4294967295 != 195 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ci
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	cW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	cX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	Fn9060(m, b+496, b+400, b+384)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto f
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ci
	aS = 67
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aT
	cY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cZ
	Fn9060(m, b+496, b+432, b+416)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto f
j:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	goto f
B:
	j = Y
	goto C
D:
	af = j + Z
	if Z < 4 {
		G = j
		ag = 374761393
		goto Z
	}
	F = j
	bv = 374761393
aa:
	bw = F + 4
	dN = *(*int32)(unsafe.Add(a, uint32(D+4+F)))
	bx = base.I32_rotl(dN*-1028477379+bv, int32(17)) * 668265263
	if F+8 <= af {
		F = bw
		bv = bx
		goto aa
	}
	G = bw
	ag = bx
Z:
	if af == G {
		ah = ag
		goto ab
	}
	dO = *(*int32)(unsafe.Add(a, uint32(D+G)+4))
	by = -1
	ah = base.I32_rotl(dO&int32(int64(by<<(uint((af-G)<<3)%32))^int64(by))*-1028477379+ag, int32(17)) * 668265263
ab:
	bz = (int32(uint32(ah)>>15) ^ ah) * -2048144777
	bA = (int32(uint32(bz)>>13) ^ bz) * -1028477379
	t = int32(uint32(bA)>>16) ^ bA
	goto n
E:
	bg = bf + j
	bh = 0
	bi = bh
	aa = bh
	q = j + 2
	ab = 374761393
ac:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(D+q+2))))
	bk = int32(int64(bj&255<<(uint(aa)%32)) | int64(bi))
	bl = aa + 8
	if bl != 32 {
		ac = bk
		E = bl
		r = ab
		goto ad
	}
	bm = 0
	ac = bm
	E = bm
	r = base.I32_rotl(bk*-1028477379+ab, int32(17)) * 668265263
ad:
	bn = int32(uint32(bj) >> 8)
	if bn == 0 {
		ad = ac
		ae = E
		goto ae
	}
	bo = int32(int64(bn<<(uint(E)%32)) | int64(ac))
	bp = E + 8
	if bp == 32 {
		goto af
	}
	ad = bo
	ae = bp
ae:
	if bg <= q {
		goto ag
	}
	bs = ad
	bt = ae
	bu = r
ah:
	bi = bs
	aa = bt
	q = q + 2
	ab = bu
	goto ac
ag:
	if ae == 0 {
		s = r
		goto g
	}
	s = base.I32_rotl(ad*-1028477379+r, int32(17)) * 668265263
	goto g
af:
	bq = base.I32_rotl(bo*-1028477379+r, int32(17)) * 668265263
	br = 0
	if q < bg {
		bs = br
		bt = br
		bu = bq
		goto ah
	}
	s = bq
	goto g
e:
	if h == 0 {
		goto b
	}
	d = g + h
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if eo&2 == 0 {
		goto A
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = eq + 1
	eL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	i = g + base.I32_trunc_sat_f64_u(eL)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ce&16 == ep {
		cf = ce
		goto ai
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = es + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	cf = et
ai:
	if cf&8 != 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = eu + -1
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if h != cg*20+ev {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+15)) = 0
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(d))) = a3
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	goto b
K:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if bW&8 != 0 {
		goto aj
	}
	if an < 1 {
		goto b
	}
	w = v
ak:
	ao = g + w
	ea = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ea != t {
		goto al
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if bX == base.I32_trunc_sat_f64_u(z) {
		h = w
		goto e
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(bX)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	de = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	eb = Fn10130(m, b+128, b+112)
	a = m.M
	if eb != 0 {
		h = w
		goto e
	}
al:
	bY = w + 20
	if bY < bQ {
		w = bY
		goto ak
	}
	goto b
L:
	bT = bR
	goto M
aj:
	if bW&32 == 0 {
		goto am
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dh
	bZ = b + 592
	ec = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = *(*float64)(unsafe.Add(a, uint32(b+176)))
	L = b0 + base.I32_trunc_sat_f64_u(eK)
	ed = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ap = b0 + ed
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+19)))
	N = aq & 31
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	b2 = int32(1) << (uint(aq) % 32)
	if b2 < 16 {
		O = ec
		goto u
	}
	if 15 < uint32(N) {
		goto an
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(N) % 32))
ao:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	O = base.I32_trunc_sat_f64_s(A)
u:
	ar = int32(int64(ap) + int64(int32(20)<<(uint(aq)%32)))
	if O == 0 {
		goto ap
	}
	base.MemoryFill(m, ar, int32(0), O)
ap:
	if b1 < 1 {
		goto aq
	}
	P = 0
ar:
	ef = *(*int32)(unsafe.Add(a, uint32(ap+P*20)))
	b3 = ef
as:
	x = b3 & int32(int64(int32(2)<<(uint(N)%32))+int64(int32(-1)))
	if b2 < 32769 {
		goto at
	}
	b4 = 2
	b5 = ar + int32(uint32(x)>>(uint(b4)%32))*20 + x<<(uint(b4)%32)&12
	eg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if eg != 0 {
		goto w
	}
	b6 = P + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	as = b6
au:
	if as != b1 {
		P = as
		goto ar
	}
aq:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(bZ))) = a1
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = a1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	ej = ei & 223
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(ej)
am:
	b9 = g + v
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+19)))
	ca = int32(int64(b9) + int64(int32(20)<<(uint(at)%32)))
	cb = t
av:
	y = cb & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if int32(1)<<(uint(at)%32) < 32769 {
		goto aw
	}
	cc = 2
	ek = *(*int32)(unsafe.Add(a, uint32(ca+int32(uint32(y)>>(uint(cc)%32))*20+y<<(uint(cc)%32)&12)))
	au = ek
ax:
	if au == 0 {
		goto b
	}
	av = v + -20 + au*20
	aw = g + av
	em = *(*int32)(unsafe.Add(a, uint32(aw)))
	if em != t {
		goto ay
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if cd == base.I32_trunc_sat_f64_u(z) {
		h = av
		goto e
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	di = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dj
	en = Fn10130(m, b+160, b+144)
	a = m.M
	if en != 0 {
		h = av
		goto e
	}
ay:
	cb = y + 1
	goto av
v:
	ee = Fn10005(m, A)
	a = m.M
	O = ee
	goto u
an:
	A = base.F64_convert_i32_s(int32(10) << (uint(N) % 32))
	goto ao
az:
	b8 = P + 1
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(b8)
	as = b8
	goto au
w:
	b3 = x + 1
	goto as
at:
	b7 = ar + x>>3*20 + x<<1&14
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if eh == 0 {
		goto az
	}
	goto w
aw:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ca+y>>3*20+y<<1&14))))
	au = el
	goto ax
t:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	ew = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ew)
	ex = 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ez = ey | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(ez)
	goto b
}
func Fn9112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, cn, co, cp, l, cq, cr, U, cs, ct, V, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, b, W, aF, x, cH, e, cI, aG, aH, c, aI, aJ, X, Y, aK int32
	var aL, y, Z, aM, aN, g, cJ, aO, aP, G, H, aQ, aR, aS, aT, aa int32
	var cK, ab, aU, aV, aW, aX, ac, h, aY, cL, aZ, a0, ad, I, cM, a1 int32
	var a2, a3, a4, ae, cN, z, a5, a6, a7, a8, af, cO, A, a9, ba, bb int32
	var bc, ag, cP, ah, J, bd, be, ai, aj, i, ak, al, cQ, bf, B, bg int32
	var bh, bi, bj, am, bk, bl, K, bm, bn, bo, bp, an, L, bq, br, bs int32
	var bt, ao, n, bu, ap, cR, cS, bv, cT, cU, bw, cV, cW, bx, cX, cY int32
	var by, cZ, bz, bA, c0, c1 int32
	var c2, s, bB, bC, bD, bE, bF, N, C, o, bG, bH, bI, O, bJ, bK float64
	var t, u, p, bL, P, bM, bN, D, bO, bP, v, bQ, bR, bS, Q, aq float64
	var ar, bT, as, at, w, E, bU, bV, au, bW, bX, bY, bZ, b0, b1, b2 float64
	var j, b3, b4, b5, av, aw, ax, ay, az, R, S, c3, c4, b6, b7, b8 float64
	var c5, c6, b9, ca, cb, cc, aA, cd, d, ce, c7, c8, c9, aB, aC, aD float64
	var cf, da, k, q, cg, ch, ci, cj, ck, aE, T, F, cl, cm float64
	_, _ = cQ, cZ
	f = 0
	cG = m.G0
	b = cG - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	c2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(c2)
	aF = 2147483647
	if uint32(W) < uint32(aF) {
		goto D
	}
	x = aF
E:
	cH = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*int32)(unsafe.Add(a, uint32(e+W)))
	s = base.F64_add(base.F64_convert_i32_u(x), base.F64_convert_i32_s(cI))
	if base.F64_gt(s, float64(-2.147483649e+09)) == cH {
		goto j
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_s(s)
F:
	aI = e + x
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	switch aJ + -43 {
	case 0, 2:
		goto G
	default:
	}
	bD = math.Float64frombits(uint64(0x7ff8000000000000))
	y = x + 4
	if c < y {
		C = bD
		g = y
		goto d
	}
	Z = 0
	bE = float64(0)
H:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e+y+Z))))
	if uint32((aM+-58)&255) < 246 {
		C = bD
		g = y
		goto d
	}
	bF = base.F64_add(base.F64_mul(bE, float64(10)), base.F64_convert_i32_u(aM+-48))
	aN = Z + 1
	if aN != 4 {
		Z = aN
		bE = bF
		goto H
	}
	C = bF
	g = y
d:
	if c <= g {
		o = float64(0)
		goto I
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+g)+4)))
	o = base.F64_convert_i32_u(cJ)
I:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	G = base.I32_trunc_sat_f64_s(o)
J:
	switch G + -45 {
	case 0, 2:
		goto K
	default:
		h = g
		t = float64(0)
		u = float64(1)
	}
f:
	aY = h + 1
	if c <= aY {
		p = float64(0)
		goto L
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e+h)+4)))
	p = base.F64_convert_i32_u(cL)
L:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto l
	}
	ad = base.I32_trunc_sat_f64_s(p)
M:
	I = e + h
	if ad&-33 == 84 {
		goto m
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if base.B2i32(ad == 32)&base.B2i32(uint32((cM+-48)&255) < 10) != 0 {
		goto m
	}
	if G == 47 {
		goto N
	}
	bL = float64(0)
O:
	P = float64(0)
	ap = h
	av = P
	aw = bL
	ax = P
	ay = P
	az = P
n:
	if base.F64_gt(u, float64(31)) != 0 {
		goto e
	}
	if base.F64_lt(u, float64(1)) != 0 {
		goto e
	}
	if base.F64_gt(t, float64(11)) != 0 {
		goto e
	}
	if base.F64_lt(t, float64(0)) != 0 {
		goto e
	}
	if ap == c {
		goto P
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
a:
	m.G0 = b + 368
	return
j:
	if base.F64_lt(s, float64(0)) != 0 {
		goto Q
	}
	aG = 2147483647
R:
	if base.F64_ne(s, s) != 0 {
		goto S
	}
	aH = aG
T:
	c = aH
	goto F
D:
	x = W
	goto E
Q:
	aG = -2147483648
	goto R
S:
	aH = 0
	goto T
o:
	if aJ != 45 {
		C = N
		g = X
		goto d
	}
	if base.F64_ne(N, float64(0)) != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
p:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto o
G:
	X = x + 7
	if c < X {
		goto p
	}
	Y = 0
	bB = float64(0)
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aI+5+Y))))
	if uint32((aK+-58)&255) < 246 {
		goto p
	}
	bC = base.F64_add(base.F64_mul(bB, float64(10)), base.F64_convert_i32_u(aK+-48))
	aL = Y + 1
	if aL != 6 {
		Y = aL
		bB = bC
		goto V
	}
	N = bC
	goto o
U:
	C = base.F64_neg(N)
	g = X
	goto d
k:
	if base.F64_lt(o, float64(0)) != 0 {
		goto W
	}
	aO = 2147483647
X:
	if base.F64_ne(o, o) != 0 {
		goto Y
	}
	aP = aO
Z:
	G = aP
	goto J
W:
	aO = -2147483648
	goto X
Y:
	aP = 0
	goto Z
K:
	H = g + 3
	if c < H {
		O = math.Float64frombits(uint64(0x7ff8000000000000))
		goto aa
	}
	aQ = 0
	aR = aQ
	aS = aQ
	bG = float64(0)
ab:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+g+aR+5))))
	if 246 <= uint32((aT+-58)&255) {
		goto ac
	}
	bI = math.Float64frombits(uint64(0x7ff8000000000000))
ad:
	O = base.F64_add(bI, float64(-1))
aa:
	if c <= H {
		goto q
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e+H)+4)))
	if G != cK {
		goto q
	}
	ab = g + 6
	if c < ab {
		goto r
	}
	aU = 0
	aV = aU
	aW = aU
	bJ = float64(0)
ae:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+g+aV+8))))
	if uint32((aX+-58)&255) < 246 {
		goto r
	}
	bK = base.F64_add(base.F64_mul(bJ, float64(10)), base.F64_convert_i32_u(aX+-48))
	ac = 1
	if aW&ac == 0 {
		aV = ac
		aW = ac
		bJ = bK
		goto ae
	}
	h = ab
	t = O
	u = bK
	goto f
af:
	bI = bH
	goto ad
ac:
	bH = base.F64_add(base.F64_mul(bG, float64(10)), base.F64_convert_i32_u(aT+-48))
	aa = 1
	if aS&aa == 0 {
		aR = aa
		aS = aa
		bG = bH
		goto ab
	}
	goto af
q:
	h = H
	t = O
	u = float64(1)
	goto f
r:
	h = ab
	t = O
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
l:
	if base.F64_lt(p, float64(0)) != 0 {
		goto ag
	}
	aZ = 2147483647
ah:
	if base.F64_ne(p, p) != 0 {
		goto ai
	}
	a0 = aZ
aj:
	ad = a0
	goto M
ag:
	aZ = -2147483648
	goto ah
ai:
	a0 = 0
	goto aj
m:
	if c < h+3 {
		goto s
	}
	a1 = 0
	a2 = a1
	a3 = a1
	bM = float64(0)
ak:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aY+a2)+4)))
	if uint32((a4+-58)&255) < 246 {
		goto s
	}
	bN = base.F64_add(base.F64_mul(bM, float64(10)), base.F64_convert_i32_u(a4+-48))
	ae = 1
	if a3&ae == 0 {
		a2 = ae
		a3 = ae
		bM = bN
		goto ak
	}
	D = bN
al:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(I)+7)))
	if cN == 58 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
N:
	bL = float64(1)
	goto O
s:
	D = math.Float64frombits(uint64(0x7ff8000000000000))
	goto al
am:
	z = h + 6
	if c < z {
		goto t
	}
	a5 = 0
	a6 = a5
	a7 = a5
	bO = float64(0)
an:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+a6+8))))
	if uint32((a8+-58)&255) < 246 {
		goto t
	}
	bP = base.F64_add(base.F64_mul(bO, float64(10)), base.F64_convert_i32_u(a8+-48))
	af = 1
	if a7&af == 0 {
		a6 = af
		a7 = af
		bO = bP
		goto an
	}
	v = bP
ao:
	if z < c {
		goto ap
	}
	aj = z
	at = float64(0)
u:
	i = aj
	w = at
	E = float64(0)
v:
	if base.F64_gt(D, float64(24)) != 0 {
		goto g
	}
	if base.F64_gt(v, float64(59)) != 0 {
		goto g
	}
	if base.F64_gt(w, float64(59)) != 0 {
		goto g
	}
	if base.F64_eq(D, float64(24))&base.F64_gt(base.F64_add(base.F64_add(v, w), E), float64(0)) == 0 {
		goto aq
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
t:
	v = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ao
ap:
	bQ = float64(0)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e+z)+4)))
	if cO&255 != 58 {
		i = z
		w = bQ
		E = bQ
		goto v
	}
	A = h + 9
	if c < A {
		goto w
	}
	a9 = 0
	ba = a9
	bb = a9
	bR = float64(0)
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I+ba+11))))
	if uint32((bc+-58)&255) < 246 {
		goto w
	}
	bS = base.F64_add(base.F64_mul(bR, float64(10)), base.F64_convert_i32_u(bc+-48))
	ag = 1
	if bb&ag == 0 {
		ba = ag
		bb = ag
		bR = bS
		goto ar
	}
	Q = bS
as:
	if c <= A {
		aj = A
		at = Q
		goto u
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e+A)+4)))
	if cP&255 != 46 {
		aj = A
		at = Q
		goto u
	}
	ah = h + 10
	if c <= ah {
		goto at
	}
	J = ah
	aq = float64(0)
	ar = float64(100)
au:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+J+4))))
	if uint32((bd+-58)&255) < 246 {
		ai = J
		as = aq
		goto av
	}
	bT = base.F64_add(base.F64_mul(base.F64_convert_i32_u(bd+-48), ar), aq)
	be = J + 1
	if c != be {
		J = be
		aq = bT
		ar = base.F64_div(ar, float64(10))
		goto au
	}
	ai = c
	as = bT
av:
	if ai != ah {
		goto aw
	}
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
w:
	Q = math.Float64frombits(uint64(0x7ff8000000000000))
	goto as
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = as
	i = ai
	w = Q
	E = base.F64_floor(as)
	goto v
aq:
	ak = e + i
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	cQ = base.B2i32(c <= i)
	if c <= i {
		goto x
	}
	if al&-33&255 != 90 {
		goto x
	}
	bu = i + 1
	b5 = v
ax:
	ap = bu
	av = D
	aw = float64(0)
	ax = b5
	ay = w
	az = E
	goto n
y:
	ap = i
	av = D
	aw = float64(1)
	ax = v
	ay = w
	az = E
	goto n
x:
	if c <= i {
		goto y
	}
	bf = al & 255
	if base.B2i32(bf == 43)|base.B2i32(bf == 45) == 0 {
		goto y
	}
	B = i + 3
	if c < B {
		goto z
	}
	bg = 0
	bh = bg
	bi = bg
	bU = float64(0)
ay:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak+bh+5))))
	if uint32((bj+-58)&255) < 246 {
		goto z
	}
	bV = base.F64_add(base.F64_mul(bU, float64(10)), base.F64_convert_i32_u(bj+-48))
	am = 1
	if bi&am == 0 {
		bh = am
		bi = am
		bU = bV
		goto ay
	}
	au = bV
az:
	bW = float64(0)
	if c <= B {
		n = B
		j = bW
		goto c
	}
	bk = e + B
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if bl != 58 {
		goto aA
	}
	bX = math.Float64frombits(uint64(0x7ff8000000000000))
	K = i + 6
	if c < K {
		n = K
		j = bX
		goto c
	}
	bm = 0
	bn = bm
	bo = bm
	bY = float64(0)
aB:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ak+bn+8))))
	if uint32((bp+-58)&255) < 246 {
		n = K
		j = bX
		goto c
	}
	bZ = base.F64_add(base.F64_mul(bY, float64(10)), base.F64_convert_i32_u(bp+-48))
	an = 1
	if bo&an == 0 {
		bn = an
		bo = an
		bY = bZ
		goto aB
	}
	n = K
	j = bZ
c:
	if base.F64_gt(au, float64(23)) != 0 {
		goto aC
	}
	if base.F64_gt(j, float64(59)) == 0 {
		goto aD
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
z:
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	goto az
aA:
	if 9 < uint32((bl+-48)&255) {
		n = B
		j = bW
		goto c
	}
	b0 = math.Float64frombits(uint64(0x7ff8000000000000))
	L = i + 5
	if c < L {
		n = L
		j = b0
		goto c
	}
	bq = 0
	br = bq
	bs = bq
	b1 = float64(0)
aE:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bk+br)+4)))
	if uint32((bt+-58)&255) < 246 {
		n = L
		j = b0
		goto c
	}
	b2 = base.F64_add(base.F64_mul(b1, float64(10)), base.F64_convert_i32_u(bt+-48))
	ao = 1
	if bs&ao == 0 {
		br = ao
		bs = ao
		b1 = b2
		goto aE
	}
	n = L
	j = b2
	goto c
aD:
	b3 = base.F64_add(base.F64_mul(au, float64(60)), j)
	if al&255 == 43 {
		goto aF
	}
	b4 = b3
aG:
	bu = n
	b5 = base.F64_add(v, b4)
	goto ax
aF:
	b4 = base.F64_neg(b3)
	goto aG
P:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = u
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	cn = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	Fn9092(m, b+352, b+192, b+176, b+160)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ax
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	cq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	R = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	cs = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	ct = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	Fn8711(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	S = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bv = 1
	if base.I32_wrap_i64(U) != bv {
		bw = bv
		goto aH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	if U != 1 {
		goto aI
	}
	b6 = R
	b7 = R
aJ:
	b8 = base.F64_sub(b7, b6)
	bw = base.F64_ne(b8, b8)
aH:
	if base.I32_wrap_i64(V) != 1 {
		bx = 1
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	if V != 1 {
		goto aL
	}
	b9 = S
	ca = S
aM:
	cb = base.F64_sub(ca, b9)
	bx = base.F64_ne(cb, cb)
aK:
	cc = math.Float64frombits(uint64(0x7ff8000000000000))
	if bx|bw != 0 {
		d = cc
		goto A
	}
	aA = base.F64_add(base.F64_mul(R, float64(8.64e+07)), S)
	cd = base.F64_sub(aA, aA)
	if base.F64_ne(cd, cd) != 0 {
		d = cc
		goto A
	}
	d = aA
A:
	if base.F64_eq(aw, float64(0)) != 0 {
		goto aN
	}
	ce = base.F64_sub(d, d)
	if base.F64_eq(ce, ce) != 0 {
		goto aO
	}
	F = math.Float64frombits(uint64(0x7ff8000000000000))
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = F
	cl = base.F64_sub(F, F)
	if base.F64_eq(cl, cl) != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
b:
	return
aI:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	Fn9067(m, b+352, b+80)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn9067(m, b+336, b+64)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	b6 = c4
	b7 = c3
	goto aJ
aL:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	Fn9067(m, b+352, b+48)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn9067(m, b+336, b+32)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	b9 = c6
	ca = c5
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d
	cm = base.F64_sub(d, d)
	if base.F64_eq(cm, cm) != 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		aE = float64(0)
		goto h
	}
	cX = 0
	c7 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_ge(d, c7) == cX {
		goto B
	}
	cY = 0
	c8 = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_lt(d, c8) == cY {
		goto B
	}
	c9 = *(*float64)(unsafe.Add(a, _consts[62]))
	T = c9
i:
	F = base.F64_sub(d, T)
	goto aP
h:
	T = aE
	goto i
B:
	aB = float64(3.6e+06)
	aC = base.F64_mul(base.F64_floor(base.F64_div(d, aB)), aB)
	by = 0
	aD = Fn10010(m, base.F64_add(aC, float64(-5.76e+07)), by)
	a = m.M
	cf = base.F64_add(aC, aB)
	da = Fn10010(m, base.F64_add(cf, float64(5.76e+07)), by)
	a = m.M
	if base.F64_ne(aD, da) == 0 {
		cZ = 0
		*(*float64)(unsafe.Add(a, _consts[61])) = cf
		*(*float64)(unsafe.Add(a, _consts[60])) = aC
		*(*float64)(unsafe.Add(a, _consts[62])) = aD
		T = aD
		goto i
	}
	bz = 0
	k = Fn10010(m, base.F64_add(d, float64(-5.76e+07)), bz)
	a = m.M
	q = Fn10010(m, base.F64_add(d, float64(5.76e+07)), bz)
	a = m.M
	if base.F64_eq(k, q) != 0 {
		aE = k
		goto h
	}
	bA = 0
	cg = Fn10010(m, base.F64_sub(d, k), bA)
	a = m.M
	ch = Fn10010(m, base.F64_sub(d, q), bA)
	a = m.M
	if base.F64_ne(cg, k) != 0 {
		goto C
	}
	if base.F64_ne(ch, q) != 0 {
		goto C
	}
	if base.F64_gt(k, q) != 0 {
		goto aS
	}
	ci = q
aT:
	T = ci
	goto i
C:
	if base.F64_eq(cg, k) != 0 {
		goto aU
	}
	cj = q
aV:
	if base.F64_eq(ch, q) != 0 {
		goto aW
	}
	ck = k
aX:
	aE = ck
	goto h
aS:
	ci = k
	goto aT
aU:
	cj = k
	goto aV
aW:
	ck = cj
	goto aX
aQ:
	if base.F64_gt(base.F64_abs(F), float64(8.64e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	Fn9071(m, l0, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	goto a
aR:
	if base.F64_gt(base.F64_abs(d), float64(8.64e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	Fn9071(m, l0, b+16)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9692(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ae, a, af, ag, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, ar int32
	var as, k, at, au, av, l, aw, ax, ay, az, aA, aB, x, y, e, z int32
	var n, aC, aD, aE, A, aF, aG, aH, aI, o, aJ, aK, aL, h, aM, B int32
	var c, aN, aO, p, aP, aQ, q, aR, aS, aT, aU, aV, aW, C, aX, aY int64
	var D, aZ, a0, E, F, a1, a2, G, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, r, bh, bi, bj, bk, H, I, J, bl, K int64
	var L, bm, bn, bo, bp, bq, br, N, O, bs, bt, s, bu, P, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL int64
	var Q, bM, bN, bO, bP, bQ, R, bR, bS, bT, bU, bV, bW, bX, S, bY int64
	var f, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, T, U, ch, V, ci, cj, ck, W, X, cl, cm, cn, co int64
	var cp, cq, Y, Z, cr, cs, aa, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var t int64
	var ab, u, ac, cC, cD, v, ad, cE, cF, cG, cH, i, d, cI, cJ, cK float64
	var cL, cM, cN, w float64
	ae = m.G0
	a = ae - 3024
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto m
	}
	af = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(af-(a+960)) < 131073 {
		goto m
	}
	Fn8678(m, a+960)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	aN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aO
	Fn10157(m, a+3008, a+704, 1110280, 6337032)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = p
	ab = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = ab
	aP = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aQ
	Fn10157(m, a+3008, a+688, 1110384, 6337104)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	q = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = u
	if 1 < uint64(q+-1) {
		goto u
	}
	ac = float64(0)
	if base.F64_gt(u, ac)|base.F64_lt(u, ac) == 1 {
		goto n
	}
b:
	bf = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bg
	Fn10157(m, a+3008, a+496, 1110304, 6337248)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	r = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = v
	if 1 < uint64(r+-1) {
		goto v
	}
	ad = float64(0)
	if base.F64_gt(v, ad)|base.F64_lt(v, ad) == 1 {
		goto o
	}
c:
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	cH = *(*float64)(unsafe.Add(b, uint32(a)+944))
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	i = cH
	d = float64(0)
	g = bJ
w:
	bK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bL
	Fn10157(m, a+3008, a+304, 1110520, 6337392)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = Q
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bM
	if base.I32_wrap_i64(Q) != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cI = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ax = *(*int32)(unsafe.Add(b, uint32(l+base.I32_trunc_sat_f64_u(cI))))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(ax)
y:
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = d
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = R
	bR = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if bR != R {
		goto z
	}
	cJ = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if base.F64_lt(d, cJ) != 0 {
		goto p
	}
A:
	if g&-129 != 67 {
		goto B
	}
	h = -32
C:
	aM = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[63])))
	if aM != base.I32_trunc_sat_f64_u(i) {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[64]))) = 0
D:
	B = h + 4
	if B != 0 {
		h = B
		goto C
	}
B:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 3024
	return
a:
	return
n:
	aT = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aU
	Fn10157(m, a+928, a+656, 1110384, 6337176)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aW
	Fn9685(m, a+912, a+640)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+920))
	if j < 6 {
		goto d
	}
	cC = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cC) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = C
	aX = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	D = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = C
	Fn9293(m, a+896, a+624, a+608)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
E:
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = E
	F = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = E
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn9233(m, a+880, a+592, a+576)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if p&4294967167 != 67 {
		goto F
	}
	if G&4294967167 != 67 {
		goto e
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a6
	Fn10122(m, a+864, a+528, a+512)
	b = m.M
q:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = be
	goto b
u:
	if q == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aS
	aj = Fn10003(m, a+672)
	b = m.M
	if aj == 0 {
		goto b
	}
	goto n
d:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = a0
	goto E
e:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ba
	Fn9559(m, a+3008, a+560, a+544)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bc
	goto q
F:
	if p != 1 {
		goto e
	}
	if G != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	cD = *(*float64)(unsafe.Add(b, uint32(a)+880))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_add(ab, cD)
	goto q
o:
	bj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bk
	Fn10157(m, a+3008, a+464, 1110304, 6337320)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = H
	Fn9769(m, a+3008, a+448)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = J
	bl = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bl
	k = base.I32_wrap_i64(J)
	if k < 6 {
		goto f
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cE) == 0) != 0 {
		goto f
	}
	if k|128 == 195 {
		goto f
	}
	K = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = L
	bm = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = L
	Fn9293(m, a+3008, a+432, a+416)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bp
G:
	N = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = O
	bs = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bt
	Fn9233(m, a+3008, a+400, a+384)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bu
	P = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if P&4294967167 != 67 {
		goto H
	}
	if s&4294967167 != 67 {
		goto g
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = by
	Fn10122(m, a+3008, a+336, a+320)
	b = m.M
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bA
r:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bI
	goto c
v:
	if r == 0 {
		goto c
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bi
	aq = Fn10003(m, a+480)
	b = m.M
	if aq == 0 {
		goto c
	}
	goto o
f:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = br
	goto G
g:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bE
	Fn9559(m, a+3008, a+368, a+352)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bG
	goto r
H:
	if P != 1 {
		goto g
	}
	if s != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	cF = *(*float64)(unsafe.Add(b, uint32(a)+944))
	cG = *(*float64)(unsafe.Add(b, uint32(a)+880))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_add(cF, cG)
	goto r
x:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bO
	Fn9872(m, a+3008, a+288)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bQ
	goto y
p:
	bW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bX
	Fn10157(m, a+3008, a+240, 1110520, 6337464)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = S
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = d
	x = base.I32_wrap_i64(S)
	if x != 72 {
		goto I
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	e = base.I32_trunc_sat_f64_u(d)
J:
	if 2147483646 < uint32(e) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto t
	}
	cK = *(*float64)(unsafe.Add(b, uint32(a)+896))
	z = base.I32_trunc_sat_f64_u(cK)
	n = l + z
	aC = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(aC) <= uint32(e) {
		goto h
	}
	aD = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(aD) <= uint32(e) {
		goto h
	}
	aE = *(*int32)(unsafe.Add(b, uint32(n)+4))
	f = *(*int64)(unsafe.Add(b, uint32(l+aE+e<<3)))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = f
i:
	U = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = U
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ch
	if base.I32_wrap_i64(U) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(z)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	ci = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ci
	Fn9424(m, a+848, a+128, e)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
L:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ck
j:
	o = *(*int32)(unsafe.Add(b, uint32(a)+872))
	if o < 6 {
		goto k
	}
	cL = *(*float64)(unsafe.Add(b, uint32(a)+864))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cL) == 0) != 0 {
		goto k
	}
	if o|128 == 195 {
		goto k
	}
	W = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = X
	cl = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = X
	Fn9293(m, a+3008, a+112, a+96)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = co
M:
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Y
	Z = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	cr = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cs
	Fn9233(m, a+832, a+80, a+64)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if g&4294967167 != 67 {
		goto N
	}
	if aa&4294967167 != 67 {
		goto l
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cw
	Fn10122(m, a+3008, a+16, a)
	b = m.M
O:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	cN = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	w = cN
	t = cB
P:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = w
	i = w
	d = base.F64_add(d, float64(1))
	g = t
	goto w
z:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bV
	az = Fn10149(m, a+272, a+256)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != -1 {
		goto A
	}
	goto p
h:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = T
	goto i
I:
	if x&-129 != 67 {
		goto Q
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b8
	Fn9060(m, a+3008, a+192, a+176)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ca
	goto j
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	y = 0
S:
	e = y
	goto J
R:
	y = -1
	goto S
t:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b2
	Fn9878(m, a+3008, a+160, a+144)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = b4
	goto j
K:
	if f&4398046511104 != 0 {
		A = a + 3008
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
Q:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ce
	Fn9878(m, a+3008, a+224, a+208)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cg
	goto j
k:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cq
	goto M
l:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cA
	Fn9559(m, a+3008, a+48, a+32)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto O
N:
	if g != 1 {
		goto l
	}
	if aa != 1 {
		goto l
	}
	cM = *(*float64)(unsafe.Add(b, uint32(a)+832))
	w = base.F64_add(i, cM)
	t = 1
	goto P
}
func Fn9904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, d, e, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax int32
	var c, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, f, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var g, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, h int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, i, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, j int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, k, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, l, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var n, o, p, q, r, s, t, u, v, w, x, y, da, db, z, A float64
	B = m.G0
	b = B - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+1344)) < 131073 {
		goto j
	}
	Fn8678(m, b+1344)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 66 < d {
		goto y
	}
	switch d + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 29:
		goto I
	case 30:
		goto J
	case 31:
		goto K
	case 33:
		goto L
	case 34:
		goto M
	}
k:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	Fn10157(m, b+1280, b+48, 2904, 6360224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = b + 3392
	return
a:
	return
l:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	goto b
c:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	Fn9308(m, b+1328, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto l
m:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto b
d:
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	Fn9285(m, b+1328, b+272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
n:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto b
e:
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cR
	Fn9049(m, b+1328, b+400)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto n
o:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto b
f:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cN
	Fn9468(m, b+1328, b+512)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto o
p:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
	goto b
g:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	Fn8970(m, b+1328, b+672)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto p
q:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	goto b
h:
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cF
	Fn9422(m, b+1328, b+800, b+784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
N:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cn
	Fn8778(m, b+1136, b+1120)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(l+-1) {
		goto O
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto i
	}
r:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cz
	Fn9447(m, b+1296, b+1024)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
P:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	goto b
Q:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	db = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(db))+12))
	if ai == ag {
		goto R
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cb
	Fn10157(m, b+1312, b+992, 2904, 6354608)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	Fn9870(m, b+1328, b+976, b+960, b+944)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
S:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	goto b
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 36 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 67
	da = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(da))
V:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto b
M:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bV
	Fn8778(m, b+1168, b+896)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(k+-1) {
		goto W
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto s
	}
	goto h
L:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	Fn8778(m, b+1184, b+768)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(j+-1) {
		goto X
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto t
	}
	goto g
K:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678436269838041088
	goto b
J:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	Fn9632(m, l0, b+640)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
I:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	Fn9448(m, l0, b+624)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
H:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	Fn8778(m, b+1200, b+608)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(i+-1) {
		goto Y
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto u
	}
	goto f
G:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	Fn8778(m, b+1216, b+496)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(h+-1) {
		goto Z
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto v
	}
	goto e
F:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	Fn8748(m, l0, b+384)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
E:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	Fn8778(m, b+1232, b+368)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(g+-1) {
		goto aa
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto w
	}
	goto d
D:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	Fn8778(m, b+1248, b+256)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(f+-1) {
		goto ab
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto x
	}
	goto c
C:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	Fn9288(m, l0, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
B:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn9521(m, l0, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
A:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn8970(m, l0, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
z:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn9422(m, l0, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
y:
	if 80 < d {
		goto ac
	}
	if d == 67 {
		goto T
	}
	if d == 72 {
		goto Q
	}
	goto k
ac:
	if d == 81 {
		goto N
	}
	if d != 195 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = az
	e = b + 1008
	aA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto b
x:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	Fn10157(m, b+1312, b+224, 2904, 6354176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	Fn9870(m, b+1328, b+208, b+192, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
ab:
	if f == 0 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	I = Fn10003(m, b+240)
	a = m.M
	if I == 0 {
		goto c
	}
	goto x
w:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	Fn10157(m, b+1312, b+336, 2904, 6354248)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	Fn9870(m, b+1328, b+320, b+304, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
aa:
	if g == 0 {
		goto d
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto d
	}
	goto w
v:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bj
	Fn10157(m, b+1312, b+464, 2904, 6354320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	Fn9870(m, b+1328, b+448, b+432, b+416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
Z:
	if h == 0 {
		goto e
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	Q = Fn10003(m, b+480)
	a = m.M
	if Q == 0 {
		goto e
	}
	goto v
u:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bv
	Fn10157(m, b+1312, b+576, 2904, 6354392)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bB
	Fn9870(m, b+1328, b+560, b+544, b+528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
Y:
	if i == 0 {
		goto f
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	T = Fn10003(m, b+592)
	a = m.M
	if T == 0 {
		goto f
	}
	goto u
t:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bN
	Fn10157(m, b+1312, b+736, 2904, 6354464)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bT
	Fn9870(m, b+1328, b+720, b+704, b+688)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
X:
	if j == 0 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bL
	Y = Fn10003(m, b+752)
	a = m.M
	if Y == 0 {
		goto g
	}
	goto t
s:
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	Fn10157(m, b+1312, b+864, 2904, 6354536)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b5
	Fn9870(m, b+1328, b+848, b+832, b+816)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto q
W:
	if k == 0 {
		goto h
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bX
	ab = Fn10003(m, b+880)
	a = m.M
	if ab == 0 {
		goto h
	}
	goto s
U:
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b7
	Fn8955(m, b+1152, b+912)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto V
R:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cj
	Fn8741(m, b+1328, b+928)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto S
i:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
	Fn10157(m, b+1264, b+1088, 2904, 6360152)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cx
	Fn9870(m, b+1296, b+1072, b+1056, b+1040)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto P
O:
	if l == 0 {
		goto r
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cp
	am = Fn10003(m, b+1104)
	a = m.M
	if am == 0 {
		goto r
	}
	goto i
	goto i
}
